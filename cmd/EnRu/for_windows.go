//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/abakum/EnRu/internal/winhotkey"
	"github.com/jxeng/shortcut"
	"golang.org/x/sys/windows"
)

const (
	WH_KEYBOARD_LL                 = 13
	WH_MOUSE_LL                    = 14
	WM_INPUTLANGCHANGEREQUEST      = 0x0050
	GW_HWNDPREV                    = 3
	spiGetThreadLocalInputSettings = 0x104E
	inputTag                       = 0x456E5275
	llkhfInjected                  = 0x10
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procSetWindowsHookEx         = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx           = user32.NewProc("CallNextHookEx")
	procUnhookWindowsHookEx      = user32.NewProc("UnhookWindowsHookEx")
	procPostMessage              = user32.NewProc("PostMessageW")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetMessage               = user32.NewProc("GetMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procDispatchMessage          = user32.NewProc("DispatchMessageW")
	procGetWindow                = user32.NewProc("GetWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetClassName             = user32.NewProc("GetClassNameW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetKeyboardLayout        = user32.NewProc("GetKeyboardLayout")
	procSystemParametersInfo     = user32.NewProc("SystemParametersInfoW")

	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	procBeep = kernel32.NewProc("Beep")

	hook            uintptr
	mouseHookHandle uintptr
	detector        ctrlDetector
	switchTo        chan switchRequest
	hookTrace       chan ctrlTrace
	vncTestMode     string // Set via -ldflags -X to enable VNC tap tracing.
)

type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type ctrlTrace struct {
	message string
	event   KBDLLHOOKSTRUCT
	wm      uintptr
}

type switchRequest struct {
	index      int
	foreground winhotkey.Foreground
}

func readInputScope() (bool, error) {
	var local int32
	ok, _, err := procSystemParametersInfo.Call(spiGetThreadLocalInputSettings, 0, uintptr(unsafe.Pointer(&local)), 0)
	if ok == 0 {
		return false, fmt.Errorf("SystemParametersInfoW: %w", err)
	}
	return local != 0, nil
}

func printInputScope(local bool, err error) {
	switch {
	case err != nil:
		fmt.Printf("Область ввода не определена: %v; используется прежний маршрут EnRu\n", err)
	case local:
		fmt.Println("Область ввода: разная для окон (SPI=TRUE); используется эмуляция сочетаний")
	default:
		fmt.Println("Область ввода: общая (SPI=FALSE); используется прежний маршрут EnRu")
	}
}

type MSG struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
	Private uint32
}

type POINT struct {
	X, Y int32
}

// Abs возвращает абсолютный путь, приводя букву диска к нижнему регистру (только для Windows).
func Abs(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	// Если путь начинается с буквы диска (например, "C:\"), делаем её строчной.
	if len(absPath) > 1 && absPath[1] == ':' {
		absPath = strings.ToLower(absPath[:1]) + absPath[1:]
	}

	return absPath, nil
}

func resolveExe() string {
	exe, err := os.Executable()
	if err == nil {
		// Как в маке
		exe, err = filepath.EvalSymlinks(exe)
	}

	if err != nil {
		if lp, err := exec.LookPath(os.Args[0]); err == nil {
			return lp
		} else if abs, err := Abs(os.Args[0]); err == nil {
			return abs
		}
		return ""
	}
	return exe
}

func printVersionInfo() {
	s := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		s = "Собрано " + info.GoVersion
	}
	majorVersion, minorVersion, buildNumber := windows.RtlGetNtVersionNumbers()
	fmt.Println(Description, exe, VERSION, s, fmt.Sprintf("%d.%d.%d on %s", majorVersion, minorVersion, buildNumber, runtime.GOARCH))
}

func playBeep(freq uint) {
	procBeep.Call(uintptr(freq), uintptr(BeepDuration.Milliseconds()))
}

func setHook() error {
	callback := windows.NewCallback(keyboardHook)
	r, _, err := procSetWindowsHookEx.Call(
		WH_KEYBOARD_LL,
		callback,
		0,
		0,
	)

	if r == 0 {
		return fmt.Errorf("SetWindowsHookEx WH_KEYBOARD_LL: %v", err)
	}

	hook = r
	mouse, _, err := procSetWindowsHookEx.Call(WH_MOUSE_LL, windows.NewCallback(mouseHook), 0, 0)
	if mouse == 0 {
		unhook()
		return fmt.Errorf("SetWindowsHookEx WH_MOUSE_LL: %w", err)
	}
	mouseHookHandle = mouse
	return nil
}

func unhook() {
	if mouseHookHandle != 0 {
		procUnhookWindowsHookEx.Call(mouseHookHandle)
		mouseHookHandle = 0
	}
	if hook != 0 {
		procUnhookWindowsHookEx.Call(hook)
		hook = 0
	}
}

func messageLoop() error {
	var msg MSG
	for {
		// Блокирующее ожидание сообщений
		ret, _, err := procGetMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
			0,
			0,
			0,
		)

		switch int32(ret) {
		case 0:
			return nil
		case -1:
			return fmt.Errorf("GetMessageW: %w", err)
		}

		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func mouseHook(nCode int32, wParam, lParam uintptr) uintptr {
	if nCode == 0 && detector.mouseEvent(wParam) {
		traceCtrl("Ctrl: тап отменён кнопкой мыши")
	}
	result, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return result
}

func keyboardHook(nCode int32, wParam uintptr, lParam unsafe.Pointer) uintptr {
	result, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(lParam))
	if nCode != 0 {
		return result
	}
	kb := (*KBDLLHOOKSTRUCT)(lParam)
	if hookTrace != nil && (kb.VkCode == vkLeftCtrl || kb.VkCode == vkRightCtrl || kb.VkCode == 0x11) {
		queueCtrlTrace(ctrlTrace{event: *kb, wm: wParam})
	}
	if kb.Flags&llkhfInjected != 0 && kb.DwExtraInfo == inputTag {
		if kb.VkCode == vkLeftCtrl || kb.VkCode == vkRightCtrl {
			traceCtrl("Ctrl: собственное событие SendInput пропущено")
		}
		return result
	}
	index, trace := detector.event(wParam, kb.VkCode, time.Now())
	traceCtrl(trace)
	if index >= 0 {
		foreground := winhotkey.CaptureForeground()
		select {
		case switchTo <- switchRequest{index: index, foreground: foreground}:
			traceCtrl("Ctrl: запрос переключения принят")
		default:
			traceCtrl("Ctrl: очередь переключений заполнена")
		}
	}
	return result
}

func traceCtrl(message string) {
	if message != "" {
		queueCtrlTrace(ctrlTrace{message: message})
	}
}

func queueCtrlTrace(entry ctrlTrace) {
	select {
	case hookTrace <- entry:
	default:
	}
}

func switchLanguage(hkl uintptr, layoutID string, switchWord func(uintptr)) {
	hwnd, _, err := procGetForegroundWindow.Call()
	if hwnd == 0 {
		fmt.Printf("GetForegroundWindow: %v\n", err)
		return
	}

	class := getWindowClass(hwnd)
	if class == "OpusApp" {
		switchWord(hwnd)
		return
	}
	class, matched, skipped := switchLegacyWindows(hwnd, class, hkl, getWindowClass, func(hwnd uintptr) uintptr {
		prev, _, _ := procGetWindow.Call(hwnd, GW_HWNDPREV)
		return prev
	}, func(hwnd, hkl uintptr) {
		procPostMessage.Call(hwnd, WM_INPUTLANGCHANGEREQUEST, 0, hkl)
		time.Sleep(7 * time.Millisecond)
	}, getKeyboardLayout, func(hwnd uintptr) {
		procSetForegroundWindow.Call(hwnd)
	})
	if matched {
		fmt.Printf("Переключили %s на: %s\n", class, layoutID)
	} else if !skipped {
		fmt.Printf("Не удалось переключиться на: %s\n", layoutID)
	}
}

func switchLegacyWindows(hwnd uintptr, class string, hkl uintptr, windowClass func(uintptr) string, prev func(uintptr) uintptr, post func(uintptr, uintptr), layout func(uintptr) uintptr, activate func(uintptr)) (classAtSuccess string, matched, skipped bool) {
	// Итерируем через цепочку окон
	for hwnd != 0 {
		if windowClass(hwnd) == "OpusApp" {
			return "", false, true
		}
		post(hwnd, hkl)

		// Проверяем успешность
		if layout(hwnd) == hkl {
			return class, true, false
		}
		// Переходим к предыдущему окну
		hwnd = prev(hwnd)

		// Для панели задач активируем следующее окно
		if class == "Shell_TrayWnd" && hwnd != 0 {
			activate(hwnd)
			class = windowClass(hwnd)
		}
	}

	return "", false, false
}

func getWindowClass(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}

	className := make([]uint16, 256)

	length, _, _ := procGetClassName.Call(
		hwnd,
		uintptr(unsafe.Pointer(&className[0])),
		uintptr(len(className)),
	)

	if length > 0 {
		return windows.UTF16ToString(className)
	}
	return ""
}

// Функция для получения раскладки конкретного окна
func getKeyboardLayout(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}

	// Для консольных окон получаем предыдущее окно
	class := getWindowClass(hwnd)
	if class == "ConsoleWindowClass" {
		hwnd, _, _ = procGetWindow.Call(hwnd, GW_HWNDPREV)
	}

	tid, _, _ := procGetWindowThreadProcessId.Call(hwnd, 0)
	if tid == 0 {
		return 0
	}

	layout, _, _ := procGetKeyboardLayout.Call(tid)
	return layout
}

func installAutostart() error {
	// Получаем путь к папке автозагрузки
	startupDir, err := getStartupDir()
	if err != nil {
		return err
	}

	// Создаем ярлык
	shortcutPath := filepath.Join(startupDir, "EnRu.lnk")

	sc := shortcut.Shortcut{
		ShortcutPath: shortcutPath,
		Target:       exe,
		Arguments:    "--startup",
		Description:  Description,
		IconLocation: exe,
		WindowStyle:  "7",
	}

	err = shortcut.Create(sc)
	if err != nil {
		return fmt.Errorf("не удалось создать ярлык: %v", err)
	}

	fmt.Printf("Ярлык добавлен в папку автозапуска: %s\n", shortcutPath)
	return nil
}

func removeAutostart() error {
	startupDir, err := getStartupDir()
	if err != nil {
		return err
	}

	shortcutPath := filepath.Join(startupDir, "EnRu.lnk")
	err = os.Remove(shortcutPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("не удалось убрать ярлык из автозагрузки: %v", err)
	}

	fmt.Printf("Ярлык убран из: %s\n", shortcutPath)
	return nil
}

func getStartupDir() (string, error) {
	// Для текущего пользователя
	dir := os.Getenv("APPDATA")
	if dir == "" {
		return "", fmt.Errorf("не найдена переменная среды APPDATA")
	}
	return filepath.Join(dir, "Microsoft", "Windows", "Start Menu", "Programs", "Startup"), nil
}

func background(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags:    windows.CREATE_NO_WINDOW,
		NoInheritHandles: true,
	}
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
}

func startBackground(pair layoutPair) error {
	cmd := exec.Command(exe, "--background", pair[0].tip, fmt.Sprintf("%x", pair[0].hkl), pair[1].tip, fmt.Sprintf("%x", pair[1].hkl))
	background(cmd)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ошибка фонового запуска: %w", err)
	}
	_ = cmd.Process.Release()
	return nil
}

func startConsole(pair layoutPair, console bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var logf func(string, ...any)
	if console {
		logf = func(format string, args ...any) { fmt.Printf(format, args...) }
	}
	validateProfile := winhotkey.ProfileValidator([2]string{pair[0].tip, pair[1].tip})
	switcher := winhotkey.NewSwitcher([2]uintptr{pair[0].hkl, pair[1].hkl}, inputTag, validateProfile, logf)
	switchTo = make(chan switchRequest, 8)
	if console && vncTestMode != "" {
		hookTrace = make(chan ctrlTrace, 64)
		fmt.Printf("Диагностика VNC: %s\n", vncTestMode)
	}
	if err := setHook(); err != nil {
		return err
	}
	defer unhook()
	if hookTrace != nil {
		go func() {
			for entry := range hookTrace {
				if entry.message != "" {
					fmt.Println(entry.message)
					continue
				}
				e := entry.event
				fmt.Printf("Ctrl raw: msg=0x%04X vk=0x%02X scan=0x%02X flags=0x%02X injected=%t extra=0x%X time=%d ms\n",
					entry.wm, e.VkCode, e.ScanCode, e.Flags, e.Flags&llkhfInjected != 0, e.DwExtraInfo, e.Time)
			}
		}()
	}
	scopeFailed := false
	if console {
		printLayoutPair(pair)
		local, err := readInputScope()
		printInputScope(local, err)
		scopeFailed = err != nil
		switcher.PrintBindings(logf)
		fmt.Println("Для остановки нажмите Ctrl+C")
	}
	go func() {
		for req := range switchTo {
			local, err := readInputScope()
			if console && err != nil && !scopeFailed {
				printInputScope(false, err)
			}
			scopeFailed = err != nil
			dispatchSwitch(req, local, err, switcher.Switch, func(index int) {
				switchLanguage(pair[index].hkl, pair[index].tip, func(word uintptr) {
					switcher.SwitchDirect(index, word)
				})
			}, playBeep)
		}
	}()
	return messageLoop()
}

func dispatchSwitch(req switchRequest, local bool, scopeErr error, emulated func(int, winhotkey.Foreground), legacy func(int), beep func(uint)) {
	freq := [2]uint{FreqEn, FreqRu}[req.index]
	if local && scopeErr == nil {
		emulated(req.index, req.foreground)
		beep(freq)
		return
	}
	beep(freq)
	legacy(req.index)
}
