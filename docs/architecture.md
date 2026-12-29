# Architecture

Jaywalk is one binary that plays two roles. `jaywalk server` owns the real keyboard
and mouse; `jaywalk client` replays what the server sends. Both link the same
packages, and the role only decides which half wakes up.

## Layers

```
                   cmd/jaywalk
                      │
        ┌─────────────┴─────────────┐
        │                           │
  internal/server             internal/client
        │                           │
        ├──── internal/wire ────────┤        the protocol
        │                           │
        ├──── internal/hid ─────────┤        keys as HID usages
        │                           │
  internal/layout                   │        who is next to whom
  internal/geom                     │        rectangles and edges
        │                           │
        └──── internal/platform ────┘        hooks and injection
```

| Package | Owns | Depends on |
|---|---|---|
| `internal/geom` | Rectangles, sides, and the arithmetic of where a pointer leaves and enters | nothing |
| `internal/layout` | The desk: a rectangle per screen, which one is next on a side, and snapping | `geom` |
| `internal/hid` | The key tables: HID usage ↔ Windows virtual key ↔ macOS keycode ↔ Linux key code | nothing |
| `internal/wire` | Sealed frames and every message type | `hid`, `geom` |
| `internal/platform` | Capture, injection, monitors, characters of each keyboard layout, cursor confinement, per OS | `geom`, `hid` |
| `internal/mdns` | A responder and a browser for `_jaywalk._tcp` only | nothing |
| `internal/finder` | The servers that mDNS and DNS know, as one list | `mdns` |
| `internal/clipboard` | Watching, reading and writing the clipboard of Windows | nothing |
| `internal/share` | The second connection: clipboard and files | `wire`, `clipboard` |
| `internal/update` | Looking for a release, checking it and running its installer | nothing |
| `internal/stats` | Counting what is used, only after a yes, and sending it | nothing |
| `internal/edition` | Whether the program came from the Microsoft Store, and starting with Windows there | Windows only |
| `internal/pair` | Adding a machine: who is waiting, the code, and handing over the key | `wire`, `finder` |
| `internal/server` | Which screen input goes to, and when the pointer crosses | all of the above |
| `internal/client` | Receiving and replaying | `wire`, `hid`, `platform` |
| `internal/config` | `jaywalk.yaml`, secrets, hotkey parsing | `layout` |
| `internal/gui`, `internal/tray`, `internal/setup` | The Windows settings window and the notification area | `config`, `i18n` |
| `internal/i18n` | The words of the window, in English, Portuguese and Spanish | nothing |
| `internal/session` | Launching a process inside the interactive session, from a service | Windows only |

Nothing under `internal/platform` reaches up. The server and the client talk to
it through `Capture` and `Injector`, which is what makes both testable without a
desktop.

## A keystroke, end to end

1. The person presses a key on the server. The OS hook fires on the capture
   thread and hands `internal/platform` a raw event.
2. The capture turns it into a `platform.Event` carrying an `hid.Usage`, not a
   character and not a scancode.
3. `internal/server` decides. While the pointer is at home, the event is passed
   through to the local desktop untouched. While it is away, the event is
   swallowed and turned into a `wire.Key`, with the character that the key makes
   on the server.
4. `internal/wire` seals the message with AES-GCM and writes one frame.
5. The client reads the frame, decodes it, and `internal/platform` replays the
   usage as a real key on that machine — translating the usage into whatever
   that OS wants. If that key makes another character there, the client types
   the character instead.

Crossing an edge is the same path with `wire.Enter` and `wire.Leave` around it,
plus the desk deciding at what height the pointer lands: where the two screens
are side by side, it leaves and enters at the same height of the desk.

## Clipboard and files

They have a connection of their own, so a large file never delays the mouse. The
client opens it with a ticket that the server gave in the first one. Both ends
are the same code (`share.Node`), and the server passes on what goes from one
client to another.

The clipboard is sent when the pointer enters a machine, and only if it changed.
Files are written with a temporary name and appear when they are complete. A
name that comes from the network never leaves the folder, and never replaces a
file.

## Updates

The program asks GitHub for the latest release every 12 hours, downloads the
installer and compares it with `SHA256SUMS.txt`. The installer runs in silence
when the window is closed, no file is moving and the pointer has been at home for
two minutes. An installer that fails is not tried again. Copies that did not come
from the installer, and the service, only show the link.

## Statistics

`stats.Recorder` counts what the window and the program tell it, only after the
person said yes. What it takes are constants of `event.go`: no text from the person,
no name and no message ever gets there. It keeps the events in memory, sends them
once a minute, and discards all of them with a no. The key of the service enters in
the build of a release, so a program built from the source code has nothing to send.
[Privacy](privacy.md) lists every event, and a test checks that it does.

## Package of the Microsoft Store

The same code runs from the installer and from an MSIX package. `internal/edition`
is the only place that asks Windows which one it is.

| | Installer | Package | Why |
|---|---|---|---|
| Settings | `%APPDATA%\jaywalk` | `%USERPROFILE%\.jaywalk` | Windows deletes what a package writes in `AppData` when it is uninstalled, and the keys would go with it |
| Start with Windows | `Run` key of the registry | Startup task in the manifest, off by default | The registry of a package is private. What the person turns off in Task Manager can only be turned on in Windows, so the window opens its settings |
| New versions | Asks GitHub and installs | Left to the Store | A rule of the Store |
| Firewall | A rule for the local network, as administrator | Rules in the manifest, with no question | A manifest cannot limit a rule to the local network |
| Service | `jaywalk service install` | Not available | It needs an administrator, which the Store refuses |

The first time the package opens, it copies the settings, the secret and the keys of
the installed program, which keeps its own. After that, each one follows its own path.
Only one of the two is open at a time.

## The fake platform

`internal/platform/fake` is a keyboard and mouse made of channels. It lets the
server and the client be tested whole, one against the other, with no desktop at
all — that is what `internal/server/server_test.go` drives. A test can press a
key, walk the pointer into an edge, and assert what arrived on the other side.

```bash
go test -race ./...
```

## The window

The window follows the design of [Distrodeck](https://github.com/marcelo-roman/distrodeck),
in Go and without cgo. It has two halves:

- **The drawing** (`view.go`, `pages.go`, `desk.go`, `motion.go`, `canvas.go`, `theme.go`)
  knows nothing about Windows. It paints pixels in memory and lists the parts
  that answer to the mouse. The tests run it on any system.
- **The host** (`*_windows.go`) copies those pixels to the screen. Over each
  part it keeps a real button of Windows, which draws nothing of its own: it is
  there for the key Tab, for the focus and for screen readers. Text fields are
  real fields of Windows.

Text comes from GDI at four times its size and shrinks to a mask, so it is
smooth at any scale. The background is kept between drawings, because its glow
is the slowest part.

Everything that moves goes through `motion.go`: a value has a target and glides to
it. While something moves, the host draws one picture for each one the monitor
shows. When nothing does, it draws nothing. If the animations are off in the
settings of Windows, values jump to the target.

A screen that disconnects keeps its place on the desk, and only the person
removes it. Meanwhile the pointer passes over it and lands on the next screen on
that side. No place is refused: a screen dropped far from the others goes to the
nearest edge, and a shadow shows where while it is in the air.

## Why the pointer never really moves on the server

While input is away, the server keeps the real cursor parked and re-centres it
whenever it drifts near the edge of the desktop. Warping on every event would
mean a `user32` call inside the hook a thousand times a second, which is felt as
a stutter. Only the deltas matter, and they stay exact either way.

On Windows the cursor is parked only once it is invisible. What hides it is the
transparent window over the desktop, when Windows asks that window which cursor
to show. Parking before that question shows the cursor in the middle of the
screen for an instant. If the question does not come in 50 ms, it is parked
anyway.
