# flit

One keyboard and one mouse for several machines. The pointer leaves a screen by
its edge and arrives on the next one, and whatever you type follows it. Windows
and macOS, no interface to speak of: one binary and one config file.

It is what Synergy does, in the part you use every day.

```
   roman-desk                     mba
 ┌────────────┐              ┌──────────┐
 │  keyboard  │──── edge ───▶│  replay  │
 │   mouse    │   crossing   │          │
 └────────────┘              └──────────┘
    server                      client
```

## How it works

One machine is the **server**: the one with the real keyboard and mouse. It
watches input through a system hook — `SetWindowsHookEx` on Windows,
`CGEventTap` on macOS. While the pointer is on its own screen, it only watches.

When the pointer touches an edge that has a neighbour, the server starts
**swallowing** local input, hides the pointer, and sends every move, click and
key to the client on the other side. The client replays them with `SendInput`
on Windows and `CGEventPost` on macOS. The server's real pointer stays parked
in the middle of its screen the whole time; what moves is the virtual position
the server keeps inside the client's desktop.

Keys travel as **HID usages**, not as characters and not as one platform's
scancodes. The physical key is the same on both ends whatever keyboard layout
each machine has installed.

Traffic is sealed with AES-GCM from a shared secret. Without it, anyone on the
same network could type on your machine.

## Install

```bash
go build -o flit ./cmd/flit
```

macOS needs cgo, so build it on the Mac itself (`make mac`). Windows
cross-compiles from anywhere: `make windows`.

## Use

On one machine, to make the secret:

```bash
flit keygen
```

Copy the file it wrote to every machine, or export the same value as
`FLIT_SECRET`.

On the server, a `flit.yaml` like `flit.example.yaml`, then:

```bash
flit server
```

On each client, with the same secret:

```bash
flit client -name dell
```

The client's name has to exist in the server's layout. Without `-name`, the
hostname is used. Without `-connect`, it looks for the server on the network.

```
flit discover   # servers that answered on the network
flit doctor     # what is configured, and whether the system allows reading input
flit version
```

## Emergency exits

- **`ctrl+alt+f12`** brings the pointer back to the server. It works even with
  the pointer on another machine, because the server sees every key before
  passing it on. Configurable as `home_hotkey`.
- **`lock_hotkey`** pins the pointer to the screen it is on.
- A client that crashes, freezes or stops answering gives the pointer back on
  its own: the server pings every 2s and gives up after 8s.
- The pointer does not cross with a button held down, unless
  `switch_while_held` says otherwise.

## What it does not do

Clipboard, dragging files between machines, TLS with certificates, and any
graphical interface beyond the settings window on Windows.

## Documentation

| Document | What is in it |
|---|---|
| [Architecture](docs/architecture.md) | The packages, what each layer owns, and how a keystroke travels end to end |
| [Protocol](docs/protocol.md) | The handshake, the frame format, and every message on the wire |
| [Configuration](docs/configuration.md) | Every key of `flit.yaml`, with defaults |
| [Discovery](docs/discovery.md) | mDNS, why a client finds a server, and the networks where it fails |
| [Permissions](docs/permissions.md) | macOS Accessibility, Windows hooks and elevation, the lock screen |
| [Development](docs/development.md) | Building, testing, debugging, and the traps specific to input hooks |
