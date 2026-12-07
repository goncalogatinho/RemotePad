# RemotePad

Use an **Xbox controller** (Series X|S, One, 360 — anything that works with XInput) in **PS Remote Play** on Windows.

RemotePad reads your Xbox controller through XInput and feeds a **virtual DualShock 4** created with [VIIPER](https://github.com/Alia5/VIIPER). It is a single small Go program with no external dependencies.

## Why not ViGEmBus?

Some versions of PS Remote Play ignore virtual DualShock 4 controllers created by ViGEmBus, even though they show up fine in `joy.cpl`. VIIPER emulates the controller as a real USB device over USB/IP (via the [usbip-win2](https://github.com/vadimgrn/usbip-win2) driver), and Remote Play accepts it.

## Requirements

- Windows 10/11 x64
- The **usbip-win2** driver (VIIPER needs it; see the [VIIPER docs](https://github.com/Alia5/VIIPER))
- `viiper.exe` **v0.9.0** from the [VIIPER releases](https://github.com/Alia5/VIIPER/releases/tag/v0.9.0)
  (`viiper-windows-amd64.exe`, SHA-256 `142c144f6abee8b8a5f6a1abbc7018683444de71d2e45102cde6aaab9b2223e6`)

## Installation

1. Download `RemotePad.exe` from this repository's releases, or build it (see below).
2. Download `viiper-windows-amd64.exe` v0.9.0, rename it to `viiper.exe` and put it **next to** `RemotePad.exe`.
3. Connect your Xbox controller and run `RemotePad.exe`.
4. Check `joy.cpl`: a "Wireless Controller" (DualShock 4) should appear. Then open PS Remote Play.

RemotePad starts its own hidden VIIPER server on `127.0.0.1:3262` (API) and `127.0.0.1:3261` (USB/IP), so it does not clash with other VIIPER users such as DS4Windows forks. The server is tied to a Windows Job Object and is closed automatically when RemotePad exits.

> Make sure no other tool is exposing a virtual DS4 at the same time, otherwise Remote Play may pick the wrong one.

## The window

RemotePad shows a small dark window with a gamepad drawn in pink tiles. Buttons light up as you press them, sticks glow as you move them, and everything dims when no controller is connected. Below it there is a short log and a status bar.

Closing the window keeps RemotePad running in the system tray. Right-click the tray icon for:

- **Show RemotePad**
- **Start with Windows** (adds/removes a `RemotePad` entry under `HKCU\...\CurrentVersion\Run`, started with `-minimized`)
- **Quit**

Only one instance can run at a time.

Options:

```
RemotePad.exe -api 127.0.0.1:3262 -usb 127.0.0.1:3261 -minimized
```

## Mapping

| Xbox            | DualShock 4          |
|-----------------|----------------------|
| A / B / X / Y   | Cross / Circle / Square / Triangle |
| LB / RB         | L1 / R1              |
| LT / RT         | L2 / R2 (analog)     |
| LS / RS click   | L3 / R3              |
| View            | Touchpad click       |
| Menu            | Options              |
| View + Menu     | Share                |
| Xbox (Guide)    | PS                   |
| D-pad, sticks   | D-pad, sticks        |

Rumble from the game is forwarded to the Xbox controller. If the controller disconnects, a neutral state is sent until it comes back, and it is picked up again automatically.

## Building

```
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o RemotePad.exe .
```

## Credits

- [VIIPER](https://github.com/Alia5/VIIPER) by Alia5: the virtual USB device server that makes this possible. `viiper.exe` is licensed under GPL-3.0 and is **not** included in this repository.
- [usbip-win2](https://github.com/vadimgrn/usbip-win2): the USB/IP driver for Windows.

## License

MIT — see [LICENSE](LICENSE).
