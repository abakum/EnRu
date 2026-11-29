package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"github.com/abakum/EnRu/internal/winhotkey"
	"golang.org/x/sys/windows"
)

type layoutPair [2]struct {
	tip string
	hkl uintptr
}

func main() {
	args := os.Args[1:]
	err := runWindows(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if len(args) == 0 || (args[0] != "console" && args[0] != "--background" && args[0] != "--startup") {
		pauseConsole()
	}
	if err != nil {
		os.Exit(1)
	}
}

func runWindows(args []string) error {
	var command string
	if len(args) != 0 {
		command = args[0]
	}
	if command == "--background" {
		if len(args) != 5 {
			return errors.New("не переданы две раскладки для фонового запуска")
		}
		var pair layoutPair
		for i := range pair {
			pair[i].tip = args[1+i*2]
			hkl, err := strconv.ParseUint(args[2+i*2], 16, strconv.IntSize)
			if err != nil || hkl <= 1 || pair[i].tip == "" {
				return errors.New("недопустимая цель фонового переключения")
			}
			pair[i].hkl = uintptr(hkl)
		}
		if pair[0].hkl == pair[1].hkl {
			return errors.New("цели фонового переключения совпадают")
		}
		return startConsole(pair, false)
	}

	exe = resolveExe()
	if exe == "" {
		return errors.New("не удалось определить путь к EnRu")
	}
	printVersionInfo()
	if command == "stop" {
		return stopTask()
	}
	if command == "uninstall" {
		err, dialogErr := winhotkey.RemoveSwitcher(stopTask, removeAutostart, winhotkey.OpenHotkeySettings)
		fmt.Println("Системные сочетания клавиш оставлены без изменений.")
		if err != nil {
			return fmt.Errorf("удаление EnRu не завершено: %w", err)
		}
		if dialogErr != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: не удалось открыть «Дополнительные параметры клавиш»: %v\n", dialogErr)
			fmt.Println("Откройте вручную: " + winhotkey.HotkeySettingsCommand)
		}
		return nil
	}

	switch command {
	case "install":
		winhotkey.PrintActiveDirectHotkeys("before install")
	case "", "start", "console":
		winhotkey.PrintActiveDirectHotkeys("at startup")
	}
	first, tips, err := winhotkey.ProfileLayouts(2)
	if command == "install" && first != "" && !isEnglish(first) {
		// Open the dialog after the setup attempt so it cannot change its input snapshot.
		defer suggestEnglishFirst(first)
	}
	if err != nil {
		if command == "install" {
			printManualHotkeys()
		}
		return fmt.Errorf("не удалось прочитать порядок раскладок: %w", err)
	}
	targets, err := winhotkey.LoadedLayouts(tips)
	if err != nil {
		if command == "install" {
			printManualHotkeys()
		}
		return fmt.Errorf("не удалось определить цели переключения: %w", err)
	}
	var pair layoutPair
	for i := range pair {
		pair[i].tip, pair[i].hkl = tips[i], targets[i]
	}
	if command == "install" {
		results, err := winhotkey.Install(tips, [2]uintptr{pair[0].hkl, pair[1].hkl})
		if err != nil {
			printManualHotkeys()
			return fmt.Errorf("не удалось настроить сочетания: %w", err)
		}
		for i, result := range results {
			h := result.Shortcut
			fmt.Printf("%d. %s (HKL 0x%X): ", i+1, tips[i], h.HKL)
			switch result.Status {
			case winhotkey.Kept:
				fmt.Printf("оставлено существующее %s (слот 0x%X)\n", h.Shortcut(), h.Slot)
			case winhotkey.KeptUnusable:
				fmt.Printf("оставлено существующее (слот 0x%X); предупреждение: формат не подтверждён или сочетание конфликтует\n", h.Slot)
			case winhotkey.Added:
				fmt.Printf("добавлено %s (слот 0x%X)\n", h.Shortcut(), h.Slot)
			case winhotkey.NoSlot:
				fmt.Println("пропущено: нет свободного прямого слота")
			case winhotkey.NoShortcut:
				fmt.Println("пропущено: в доступных системных таблицах не найдено свободное поддерживаемое сочетание")
			}
		}
		if err := installAutostart(); err != nil {
			return fmt.Errorf("настройка сочетаний завершена, но ярлык не создан: %w", err)
		}
	}
	if err := stopTask(); err != nil {
		if command == "install" {
			return fmt.Errorf("настройка сочетаний завершена и ярлык создан, но перезапуск не завершён: %w", err)
		}
		return err
	}
	if command == "console" {
		return startConsole(pair, true)
	}
	if err := startBackground(pair); err != nil {
		if command == "install" {
			return fmt.Errorf("настройка сочетаний завершена и ярлык создан, но EnRu не запущен: %w", err)
		}
		return err
	}
	if command == "" {
		fmt.Println("Команды: install, start, uninstall, stop, console")
		fmt.Println("install добавляет недостающие прямые сочетания для первых двух раскладок, создаёт ярлык автозагрузки и запускает EnRu.")
		fmt.Println("uninstall останавливает EnRu, удаляет его ярлык и открывает настройки клавиш, не меняя сочетания. При переходе с c1c2 выполните c1c2 stop.")
	}
	fmt.Println("EnRu запущен в фоновом режиме")
	printLayoutPair(pair)
	return nil
}

func printLayoutPair(pair layoutPair) {
	fmt.Printf("Левый Ctrl → первая раскладка: %s (HKL 0x%08X)\n", pair[0].tip, uint32(pair[0].hkl))
	fmt.Printf("Правый Ctrl → вторая раскладка: %s (HKL 0x%08X)\n", pair[1].tip, uint32(pair[1].hkl))
}

func isEnglish(tag string) bool {
	tag = strings.ToLower(tag)
	return tag == "en" || strings.HasPrefix(tag, "en-")
}

func suggestEnglishFirst(first string) {
	fmt.Printf("Первый язык: %s. Сочетания рассчитываются по текущему порядку раскладок.\n", first)
	fmt.Println("В окне «Язык» выделите английский и нажимайте «Вверх», пока он не станет первым. Если английского нет, нажмите «Добавить язык». Затем повторите EnRu install.")
	dir, err := windows.GetSystemDirectory()
	if err == nil {
		cmd := exec.Command(filepath.Join(dir, "rundll32.exe"), "shell32.dll,Control_RunDLL", "input.dll")
		background(cmd)
		err = cmd.Start()
		if err == nil {
			_ = cmd.Process.Release()
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось открыть окно «Язык»: %v\n", err)
		fmt.Println("Откройте вручную: rundll32.exe shell32.dll,Control_RunDLL input.dll")
	}
}

func printManualHotkeys() {
	fmt.Println("Ручная настройка: " + winhotkey.HotkeySettingsCommand)
	fmt.Println("На вкладке «Переключение клавиатуры» выберите нужную раскладку и нажмите «Сменить сочетание клавиш». Не меняйте строку «Между языками ввода».")
	fmt.Println("Для первых двух раскладок без назначения можно выбрать разные свободные сочетания Ctrl+цифра верхнего ряда и нажать «Применить». Другие назначения оставьте без изменений. После изменений перезапустите EnRu.")
}

func pauseConsole() {
	input, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE)
	var mode uint32
	if err != nil || windows.GetConsoleMode(input, &mode) != nil {
		return
	}
	readInput := kernel32.NewProc("ReadConsoleInputW")
	var record struct { // Win32 INPUT_RECORD.
		eventType uint16
		_         uint16
		keyDown   uint32
		_         [12]byte
	}
	var read uint32
	fmt.Print("Нажмите любую клавишу для продолжения . . .")
	for {
		ok, _, _ := readInput.Call(uintptr(input), uintptr(unsafe.Pointer(&record)), 1, uintptr(unsafe.Pointer(&read)))
		if ok == 0 || (read == 1 && record.eventType == 1 && record.keyDown != 0) {
			break
		}
	}
	fmt.Println()
}
