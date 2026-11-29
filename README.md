# EnRu
Another global keyboard layout switch by clicking the left or right `Ctrl` key<br>
Еще один глобальный переключатель раскладки клавиатуры щелчком левой или правой клавиши `Ctrl`

## Credits - благодарности:
- Rudi De Vos, Sam Liarfo, Ludovic Bocquet - for [UltraVNC](https://uvnc.com/downloads/ultravnc.html)![UltraVNC](uvnc.png)![winvnc](winvnc.png)
- Joe DF - for [AutoHotkey](https://github.com/AutoHotkey/AutoHotkey/releases)![ahk](ahk.png)
- GA, ТС - for [FFmpeg](https://ffmpeg.org/download.html)![FFmpeg](FFmpeg.png)
- Microsoft - for [VS Code](https://code.visualstudio.com/Download)![VS Code](VScode.png)

## Install - установка:
- `git clone https://github.com/abakum/EnRu.git` [![EnRu](0.ico)](https://github.com/abakum/EnRu.git)
- [download](https://github.com/AutoHotkey/AutoHotkey/releases) & install [AutoHotkey](https://github.com/AutoHotkey/AutoHotkey/releases)![ahk](ahk.png)
- run `EnRu.ahk` or `a2e.bat`

### macOS
- install [Go](https://go.dev/dl/) and Xcode Command Line Tools (`xcode-select --install`)
- add both input sources `U.S.` and `Russian` in System Settings → Keyboard → Input Sources
- build **on macOS**: `make darwin` (produces `EnRu-darwin`; cgo requires Apple frameworks, cannot cross-build from Linux/Windows)
- run `./EnRu-darwin start`
- grant **Accessibility** permission: System Settings → Privacy & Security → Accessibility (add `EnRu-darwin` / your Terminal), then restart the program
- autostart: `./EnRu-darwin install` (creates `~/Library/LaunchAgents/github.abakum.EnRu.plist`)

> Note: macOS layout switching uses a private Text Input Source API (`TISetCurrentKeyboardLayoutInputSource`) and a global keyboard `CGEventTap`, which require Accessibility permission. A future macOS update may remove the private symbol.
> Примечание: переключение раскладки на macOS использует приватный Text Input Source API (`TISetCurrentKeyboardLayoutInputSource`) и глобальный клавиатурный `CGEventTap`, для чего нужно разрешение Accessibility. Будущее обновление macOS может убрать приватный символ.

## Usage - использование:

### Windows (`EnRu.exe`, `c1c2.exe`)
- Tap left/right `Ctrl` to select the first/second input method in the Windows profile. Both programs select existing direct shortcuts for those two methods at startup. Restart the switcher after changing a shortcut or reordering input methods.<br>
  Короткое нажатие левого/правого `Ctrl` выбирает первый/второй метод ввода в профиле Windows. Обе программы подбирают уже назначенные прямые сочетания при запуске. После их изменения или перестановки методов ввода перезапустите переключатель.
- `install` tries to add a free shortcut for each of the first two methods that has no direct assignment. Other assignments are left alone. `uninstall` stops the program, removes its Startup shortcut and opens Windows Advanced Key Settings without clearing any shortcuts.<br>
  `install` подбирает свободное сочетание для каждого из первых двух методов ввода, у которого ещё нет прямого назначения. Остальные назначения не меняются. `uninstall` останавливает программу, убирает её из автозагрузки и открывает системный диалог сочетаний, ничего не очищая.
- For each unassigned layout, `install` tries `Ctrl`, `Ctrl+Shift`, then left `Alt+Shift` with each top-row digit before moving to the next digit. It starts at `1` for the first layout and `2` for the second, then tries `3` through `9` and `0`. Existing assignments are kept.<br>
  Для каждой раскладки без назначения `install` пробует `Ctrl`, `Ctrl+Shift`, затем левый `Alt+Shift` с одной и той же цифрой верхнего ряда и только потом переходит к следующей цифре. Начинает с `1` для первой раскладки и с `2` для второй, затем пробует цифры от `3` до `9` и `0`. Имеющиеся назначения сохраняются.
- `c1c2` always uses the shortcut-based route; `EnRu` uses the same route when Windows is set to use a different input method for each app window. With no usable direct shortcut, it sends one `Win+Space` only when exactly two input methods can be verified and the other layout is active. On the taskbar, focus may move to a shell tooltip; `Win+Space` through it is experimental. Otherwise `EnRu` keeps its original window-message route; Word in that mode still needs a direct shortcut.<br>
  `c1c2` всегда использует эмуляцию сочетаний; `EnRu` использует тот же путь, если Windows настроена на разные методы ввода для окон. Без подходящего прямого сочетания `Win+Space` отправляется один раз, только если подтверждены ровно два метода ввода и активна другая раскладка. На панели задач фокус может перейти на служебную подсказку оболочки; `Win+Space` через неё пока экспериментальный. В общем режиме или при ошибке чтения настройки `EnRu` сохраняет прежний путь через оконные сообщения; для Word в этом режиме по-прежнему нужно прямое сочетание.

### AutoHotkey (`EnRu.ahk`)
- Press and release the left `Ctrl` key to switch the keyboard layout to `en_US`![en_US](1.ico).<br>
Нажми и отпусти левую клавишу `Ctrl` чтоб переключить раскладку клавиатуры на `en_US`![en_US](1.ico).
- Press and release the right `Ctrl` key to switch the keyboard layout to `ru_Ru`![ru_Ru](2.ico), but if the [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html) window is active, the local keyboard layout will be `en_US`![en_US](1.ico).<br>
Нажми и отпусти правую клавишу `Ctrl` чтоб переключить раскладку клавиатуры на `ru_Ru`![ru_Ru](2.ico), но если активно окно с [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html) то раскладка локальной клавиатуры будет `en_US`![en_US](1.ico).
- You can switch the keyboard layout with the mouse by right-clicking on the tray icon.<br>
Можно переключить раскладку клавиатуры мышкой через правый клик на иконке в трэе.
- If you make the window with [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html) active then after 2 seconds or earlier, the layout of the local keyboard will switch to `en_US`![en_US](1.ico).<br>
Если сделать активным окно с [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html) то через 2 секунды или раньше раскладка локальной клавиатуры переключится `en_US`![en_US](1.ico).
- If you switch the keyboard layout not via [![EnRu](0.ico)](https://github.com/abakum/EnRu.git) then after 2 seconds or earlier, the icon in the tray will change accordingly.<br>
Если переключить раскладку клавиатуры не через [![EnRu](0.ico)](https://github.com/abakum/EnRu.git) то через 2 секунды или раньше иконка в трэе изменится соответственно.

## Story of creation - история создания:

- Previously, whichever VNC-server![vnc](vnc.png) I used, I used only [RealVNC's](https://www.realvnc.com/en/connect/download/viewer/)![RealVNC](RealVNC.png) VNC-viewer. It would send `Alt-TAB` to the VNC-server and allow me to switch keyboard layouts if the same keyboard layout switcher was set on both VNC computers.<br>
Раньше какой бы VNC-сервер![vnc](vnc.png) я не использовал пользовался только VNC-вьювером от [RealVNC](https://www.realvnc.com/en/connect/download/viewer/)![RealVNC](RealVNC.png)
Он передавал VNC-серверу `Alt-TAB` и позволял переключать раскладку клавиатур когда на обеих компьютерах с VNC стоял один и тот же переключатель раскладок клавиатур.

 - But in the [ngrokVNC](http://github.com/abakum/ngrokVNC)![ngrokVNC](ngrokVNC.png) project I had to use the encryption plugin and [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html), which, when `ScrollLock` is enabled, can transmit `Alt-TAB` to the [UltrVNC-server](https://uvnc.com/docs/uvnc-server.html)![winvnc](winvnc.png), but it was necessary to have `en_US`![en_US](1.ico) layout on the [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html) and `ru_Ru`![ru_Ru](2.ico) layout on the [![winvnc](winvnc.png)](https://uvnc.com/docs/uvnc-server.html) to transmit cyrillics.<br>
Но в проекте [ngrokVNC](http://github.com/abakum/ngrokVNC)![ngrokVNC](ngrokVNC.png) потребовалось использовать плагин шифрования и [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html), который при включении `ScrollLock` может передавать `Alt-TAB` на [VNC-сервер](https://uvnc.com/docs/uvnc-server.html)![winvnc](winvnc.png), но для передачи кириллицы нужно чтоб на [![UltraVNC](uvnc.png)](https://uvnc.com/docs/uvnc-viewer/71-viewer-gui.html)  была расскладка `en_US`![en_US](1.ico) а на [![winvnc](winvnc.png)](https://uvnc.com/docs/uvnc-server.html) `ru_Ru`![ru_Ru](2.ico)
