<img width="1246" height="773" alt="goidestudio" src="https://github.com/user-attachments/assets/f4df3ae5-ce31-4dfc-91df-23e19a2707c9" />
# GoIDE Studio

A small, fast Go IDE for Windows. One source file, no third-party dependencies, pure Win32 API.

## Features

- Go syntax highlighting, tabs, file panel, dark and light themes
- Multi-step undo/redo, find and replace, go to line, go to symbol, word completion
- Run, Stop, Build, Vet, Test, Benchmark and coverage from inside the editor
- Keyboard input and command line arguments for the running program
- Jump to compile and test errors by double-clicking the output or pressing F4
- `gofmt` on save, `go doc` lookup, `go mod init` and `go mod tidy`
- Cross-compile for Windows (console or GUI), Linux amd64 and Linux arm64
- Interface in English, Russian, Turkish and Turkmen
- Remembers your settings and open files

## Requirements

- Windows 10 or later
- [Go](https://go.dev/dl/) 1.21 or later, with `go` and `gofmt` in `PATH`

## Install

Download `GoIDE.exe` from the Releases page, or build it yourself:

```sh
go build -trimpath -ldflags="-H=windowsgui -s -w" -o GoIDE.exe .
```

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| F5 / Shift+F5 | Run / Stop |
| Ctrl+B | Build |
| Ctrl+T | Test all |
| Ctrl+Shift+F | Format |
| F4 | Next error |
| F1 | Documentation for the word at the cursor |
| Ctrl+N / Ctrl+O / Ctrl+S | New / Open / Save |
| Ctrl+Shift+S | Save all |
| Ctrl+W | Close tab |
| Ctrl+Tab | Next tab |
| Ctrl+Z / Ctrl+Y | Undo / Redo |
| Ctrl+F | Find and replace |
| Ctrl+G | Go to line |
| Ctrl+R | Go to symbol |
| Ctrl+Space | Complete word |
| Ctrl+/ | Toggle comment |
| Ctrl+D / Ctrl+Shift+K | Duplicate / delete line |
| Alt+Up / Alt+Down | Move line |
| Ctrl+E | File panel |
| Ctrl+L | Clear output |
| Ctrl+P | Menu |
| F11 | Fullscreen |

Settings are stored in `%AppData%\GoIDEStudio\settings.json`.

## Contributing

Bug reports and pull requests are welcome. Please run `gofmt` before submitting.

## Donate

If you find this project useful, you can support its development:

- **Litecoin (LTC):** `LdyZFibRH9gQUKG2GpehJex4QGc3WS131h`
- **USDT (TRC20 - Tron):** `TEpYmjFVciUVnh4BvSfCXSHb9V17ax4JWW`
- **USDT (BEP20):** `0x63e0db356d2effd01c733f90096641b6203469d0`

## License

[GPL-3.0-or-later](LICENSE)
