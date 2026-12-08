<h1 align="center">
  <img src="assets/banner.png" alt="RemotePad" width="720">
</h1>

**Play PS Remote Play on Windows with an Xbox controller, through a virtual DualShock 4 that Remote Play actually accepts.**

Written in [Go](https://go.dev/), with no external dependencies.

---

## What is this, in a few words

PS Remote Play only talks to PlayStation controllers. If all you have on your PC is an Xbox controller, you need
something that pretends to be a DualShock 4.

RemotePad does that. It reads your Xbox controller, turns every button and stick into its DualShock 4 equivalent and
feeds it to a virtual DS4 plugged in through [VIIPER](https://github.com/Alia5/VIIPER):

```
  Xbox controller           RemotePad                VIIPER              PS Remote Play
 ┌───────────────┐  XInput ┌───────────┐   TCP   ┌─────────────┐  USB  ┌──────────────┐
 │ A B X Y, LT.. │ ──────► │  mapping  │ ──────► │ virtual DS4 │ ────► │  sees a real │
 │               │ ◄────── │  250 Hz   │ ◄────── │  (USB/IP)   │       │  DualShock 4 │
 └───────────────┘ rumble  └───────────┘ rumble  └─────────────┘       └──────────────┘
```

Rumble goes the other way: when the game shakes the DS4, your Xbox controller shakes.

## Why not ViGEmBus?

The usual way to fake a DS4 on Windows is ViGEmBus, used by tools such as DS4Windows. Some versions of PS Remote
Play simply ignore those virtual controllers: they show up in `joy.cpl`, but Remote Play does not react to them.

VIIPER works differently. It emulates the controller as a real USB device over USB/IP (through the
[usbip-win2](https://github.com/vadimgrn/usbip-win2) driver), so to Windows, and to Remote Play, it looks like a
DualShock 4 was plugged into a USB port. That one Remote Play accepts.

## Mapping

| Xbox | DualShock 4 |
|------|-------------|
| A / B / X / Y | Cross / Circle / Square / Triangle |
| LB / RB | L1 / R1 |
| LT / RT | L2 / R2 (analog, plus the digital press) |
| LS / RS click | L3 / R3 |
| View | Touchpad click |
| Menu | Options |
| View + Menu | Share |
| Xbox button | PS |
| D-pad, sticks | D-pad, sticks |

The Xbox button works because RemotePad reads the controller with `XInputGetStateEx` (the hidden ordinal 100 of
`xinput1_4.dll`), which also reports the Guide button.

## How it keeps things working

- **Its own VIIPER server.** RemotePad starts `viiper.exe` hidden on `127.0.0.1:3262` (API) and `127.0.0.1:3261`
  (USB/IP), different ports from the defaults, so it does not clash with other tools that also use VIIPER.
- **Nothing left behind.** The server runs inside a Windows Job Object with *kill on close*: when RemotePad exits,
  or crashes, `viiper.exe` goes with it.
- **Controller unplugged = neutral DS4.** If the Xbox controller disconnects, RemotePad keeps sending a controller at
  rest (sticks centred, nothing pressed), so the game never sees a stuck button. When the controller comes back it
  is picked up again by itself.
- **Stream lost = new DS4.** If the connection to VIIPER drops, the virtual DS4 is recreated after a couple of
  seconds.
- **Steady timing.** The state is sent every 4 ms, with the Windows timer set to 1 ms resolution.
- **One at a time.** A second RemotePad refuses to start, so you never end up with two virtual DS4s.

## Installation

### What you need

- Windows 10 or 11, 64-bit
- The **usbip-win2** driver, which VIIPER needs (see the [VIIPER docs](https://github.com/Alia5/VIIPER))
- An **older (downgraded) version of PS Remote Play**, see below
- `viiper.exe` **v0.9.0**, from the [VIIPER releases](https://github.com/Alia5/VIIPER/releases/tag/v0.9.0)
  (`viiper-windows-amd64.exe`, SHA-256 `142c144f6abee8b8a5f6a1abbc7018683444de71d2e45102cde6aaab9b2223e6`)

### About the PS Remote Play version

RemotePad was made for, and tested with, an **older version of PS Remote Play**, installed by downgrading the
official app. Recent versions are stricter about which controllers they accept, so a virtual DS4 may not work there.

There is a catch: when an old version connects, Sony's servers ask it to update and will not let you play until you
do. To keep using it, the old version has to be patched so that it **reports itself as the latest version** to the
servers, which then stop forcing the update. RemotePad does not do any of this: it does not include, download or
modify PS Remote Play. Setting up the downgraded version is up to you.

> **Note:** running a modified PS Remote Play is not supported by Sony and may go against its terms of use. Do it
> at your own risk.

### Steps

1. Download `RemotePad.exe` from the [releases](https://github.com/goncalogatinho/RemotePad/releases).
2. Download `viiper-windows-amd64.exe` v0.9.0, rename it to `viiper.exe` and put it **in the same folder** as
   `RemotePad.exe`.
3. Connect your Xbox controller and open `RemotePad.exe`.
4. Open `joy.cpl` (Win+R → `joy.cpl`): a "Wireless Controller" should be there. Then open PS Remote Play.

> **Important:** close any other tool that is also exposing a virtual DS4 (DS4Windows, DS4 emulators…) before
> opening Remote Play, otherwise it may pick the wrong controller.

## The window

RemotePad opens a small dark window with a gamepad drawn in pink tiles:

- **Buttons light up** as you press them, triggers glow on the shoulder buttons as you squeeze them, and sticks glow
  as you move them. Handy to check the controller without opening `joy.cpl`.
- **Everything dims** when no controller is connected.
- **Log** with the last few events: server ready, DS4 created, controller connected or lost, buttons pressed.
- **Status bar** with the controller slot, the virtual DS4 and `● live` / `○ idle`.

Closing the window does **not** stop RemotePad: it keeps running in the system tray, where the icon is the same
gamepad in miniature (lit when live). Right-click the icon for:

| Menu | What it does |
|---|---|
| Show RemotePad | Brings the window back (left-click does the same) |
| Start with Windows | Adds or removes a `RemotePad` entry under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, started with `-minimized` |
| Quit | Removes the virtual DS4, stops VIIPER and exits |

### Command-line options

| Option | Default | What it does |
|---|---|---|
| `-api` | `127.0.0.1:3262` | VIIPER API address |
| `-usb` | `127.0.0.1:3261` | VIIPER USB/IP address |
| `-minimized` | off | Starts hidden in the tray |

## Building

You need [Go](https://go.dev/dl/) 1.22 or newer.

```powershell
git clone https://github.com/goncalogatinho/RemotePad.git
cd RemotePad
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui" -o RemotePad.exe .
```

`-H windowsgui` builds it without a console window. Then put `viiper.exe` next to it, as above.

## How the code is organised

```
assets/              banner and logo (rendered from the same tiles the app draws)
main.go              start-up: flags, single instance, bridge + window
bridge.go            the loop: reads the pad, streams to VIIPER, rumble, reconnects, log
mapping.go           Xbox → DS4 mapping and the 31-byte VIIPER input packet
xinput.go            XInputGetStateEx (ordinal 100) and XInputSetState
viiper.go            VIIPER TCP API: ping, bus/create, add, device stream, feedback
process_windows.go   starts viiper.exe hidden inside a kill-on-close Job Object
layout.go            the tiled gamepad: outline, button regions, how lit each tile is
ui_windows.go        the window, tray icon and menu (plain Win32 + GDI)
win32_windows.go     Win32 bindings, single instance, start with Windows
*_test.go            automated tests
```

Everything is plain Go standard library plus Windows system DLLs called through `syscall`: no cgo, no third-party
modules.

### Talking to VIIPER

VIIPER's API is a simple TCP protocol: send `<path> <payload>\0`, get one line of JSON back. RemotePad uses
`ping`, `bus/create` and `bus/<id>/add {"type":"dualshock4"}`, then opens a long-lived stream to
`bus/<id>/<devId>` and writes a 31-byte packet per frame (sticks, buttons, d-pad, triggers, touch, gyro and
accelerometer, little-endian). VIIPER answers on the same stream with 8-byte feedback packets carrying rumble and
lightbar colour.

## Tests

```powershell
go test ./...
```

They cover the button, trigger, d-pad and stick mapping (including the inverted Y axis and the extremes), the
31-byte packet layout, and the tiled gamepad (every button has tiles, the outline is symmetric, the glow stays in
range).

The images in `assets/` are generated from the same drawing code:

```powershell
$env:REMOTEPAD_ASSETS=1; go test -run TestWriteAssets
```

## Project status and limitations

RemotePad is a small personal project. Worth knowing:

- **Tested on one setup:** an Xbox Series X|S controller and a downgraded PS Remote Play (patched to report the
  latest version) on Windows 11.
- **Depends on that old Remote Play.** If Sony changes how its servers check the version, the downgraded app may stop
  connecting, and with it RemotePad stops being useful.
- **Only XInput controllers.** Xbox controllers and anything with an XInput mode work; DualShock, DualSense and
  Switch controllers do not (and do not need to: Remote Play or other tools handle them).
- **One controller,** the first one found.
- **No touchpad surface, gyro or lightbar.** The touchpad *click* works (View), but there is no way to swipe; motion
  sensors report a controller lying still.
- **Windows only,** because XInput and the virtual USB driver are Windows things.

## Ideas for the future

- Remapping buttons and adjusting stick dead zones from the window
- Picking which controller to use when there are several
- Showing the lightbar colour the game asks for on the tiles
- Using the right stick as the touchpad

## Credits

- [VIIPER](https://github.com/Alia5/VIIPER) by Alia5: the virtual USB device server that makes this possible.
  `viiper.exe` is licensed under GPL-3.0 and is **not** included in this repository; download it from its releases.
- [usbip-win2](https://github.com/vadimgrn/usbip-win2): the USB/IP driver for Windows.

PlayStation, DualShock and Xbox are trademarks of their respective owners. RemotePad is not affiliated with Sony or
Microsoft.

## Author

**Gonçalo Gatinho**, computer science and engineering student (LEIC).

## License

Distributed under the MIT license. See the [LICENSE](LICENSE) file.
