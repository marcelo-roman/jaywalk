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
| `internal/layout` | The directed graph of screens, and filling in the way back | `geom` |
| `internal/hid` | The key tables: HID usage ↔ Windows virtual key ↔ macOS keycode ↔ Linux key code | nothing |
| `internal/wire` | Sealed frames and every message type | `hid`, `geom` |
| `internal/platform` | Capture, injection, monitors, cursor confinement, per OS | `geom`, `hid` |
| `internal/mdns` | A responder and a browser for `_jaywalk._tcp` only | nothing |
| `internal/server` | Which screen input goes to, and when the pointer crosses | all of the above |
| `internal/client` | Receiving and replaying | `wire`, `hid`, `platform` |
| `internal/config` | `jaywalk.yaml`, secrets, hotkey parsing | `layout` |
| `internal/gui`, `internal/tray`, `internal/setup` | The Windows settings window and the notification area | `config`, `i18n` |
| `internal/i18n` | The words of the window, in English and Brazilian Portuguese | nothing |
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
   swallowed and turned into a `wire.Key`.
4. `internal/wire` seals the message with AES-GCM and writes one frame.
5. The client reads the frame, decodes it, and `internal/platform` replays the
   usage as a real key on that machine — translating the usage into whatever
   that OS wants.

Crossing an edge is the same path with `wire.Enter` and `wire.Leave` around it,
plus `geom.Entry` deciding at what height the pointer lands, proportional to the
two screens, so different resolutions line up.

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

- **The drawing** (`view.go`, `pages.go`, `board.go`, `canvas.go`, `theme.go`)
  knows nothing about Windows. It paints pixels in memory and lists the parts
  that answer to the mouse. The tests run it on any system.
- **The host** (`*_windows.go`) copies those pixels to the screen. Over each
  part it keeps a real button of Windows, which draws nothing of its own: it is
  there for the key Tab, for the focus and for screen readers.

Text comes from GDI at four times its size and shrinks to a mask, so it is
smooth at any scale. The background is kept between drawings, because its glow
is the slowest part.

A screen that disconnects keeps its place on the board, and only the person
removes it. Meanwhile the pointer passes over it and lands on the next screen on
that side. The window refuses a place that touches no other screen: the
pointer would never get there, and the server would not start with it.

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
