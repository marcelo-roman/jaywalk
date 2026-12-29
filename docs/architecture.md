# Architecture

Pointerdeck is one binary that plays two roles. `pointerdeck server` owns the real keyboard
and mouse; `pointerdeck client` replays what the server sends. Both link the same
packages, and the role only decides which half wakes up.

## Layers

```
                   cmd/pointerdeck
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
| `internal/hid` | The key tables: HID usage ↔ Windows virtual key ↔ macOS keycode | nothing |
| `internal/wire` | Sealed frames and every message type | `hid`, `geom` |
| `internal/platform` | Capture, injection, monitors, cursor confinement, per OS | `geom`, `hid` |
| `internal/mdns` | A responder and a browser for `_pointerdeck._tcp` only | nothing |
| `internal/server` | Which screen input goes to, and when the pointer crosses | all of the above |
| `internal/client` | Receiving and replaying | `wire`, `hid`, `platform` |
| `internal/config` | `pointerdeck.yaml`, secrets, hotkey parsing | `layout` |
| `internal/gui`, `internal/tray`, `internal/setup` | The Windows settings window and the notification area | `config`, `setup` |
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

## Why the pointer never really moves on the server

While input is away, the server keeps the real cursor parked and re-centres it
whenever it drifts near the edge of the desktop. Warping on every event would
mean a `user32` call inside the hook a thousand times a second, which is felt as
a stutter. Only the deltas matter, and they stay exact either way.
