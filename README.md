# Pointerdeck

One mouse and keyboard to share between machines. A simple and secure
alternative to Synergy, Barrier and Input Leap.

[![CI](https://github.com/marcelo-roman/pointerdeck/actions/workflows/ci.yml/badge.svg)](https://github.com/marcelo-roman/pointerdeck/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/marcelo-roman/pointerdeck)](https://github.com/marcelo-roman/pointerdeck/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

The pointer leaves a screen by its edge and arrives on the next one, and
whatever you type follows it. It runs on Windows and macOS, as one binary
and one config file. The connection is always encrypted.

```
     desktop                    notebook
 ┌────────────┐              ┌──────────┐
 │  keyboard  │──── edge ───▶│  replay  │
 │   mouse    │   crossing   │          │
 └────────────┘              └──────────┘
    server                      client
```

It was called flit until December 2026. The two do not talk to each other:
update every machine at once.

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

### Windows

Download the installer from the [latest release](https://github.com/marcelo-roman/pointerdeck/releases/latest):
`x64` for most computers, `arm64` for Windows on ARM. It asks for an
administrator only to allow Pointerdeck in the firewall.

1. Start with the machine that has the mouse and keyboard. At the end, the
   installer shows the secret of your machines. Copy it.
2. On the other machines, choose to be controlled and paste the secret.
3. On the first machine, drag the screens into the positions they have on your
   desk.

The installers are not signed: Windows may show a SmartScreen warning. Hashes
are in `SHA256SUMS.txt`.

### macOS

Requires [Go](https://go.dev/dl/) 1.26 or newer and the Apple command line
tools: `xcode-select --install`.

```bash
go install github.com/marcelo-roman/pointerdeck/cmd/pointerdeck@latest
```

Copy the `secret` file of the server, from `%APPDATA%\pointerdeck` on Windows,
to `~/Library/Application Support/pointerdeck`. If the Mac is the first machine,
`pointerdeck keygen` makes the secret. Then:

```bash
pointerdeck client
```

The Mac asks for the Accessibility permission. `pointerdeck doctor` says what is
missing, and [Permissions](docs/permissions.md) explains why.

## Use from the terminal

```bash
pointerdeck server                  # needs a pointerdeck.yaml like pointerdeck.example.yaml
pointerdeck client -name notebook   # without -name, the hostname is used
pointerdeck discover                # servers that answered on the network
pointerdeck doctor                  # what is configured, and whether the system allows reading input
pointerdeck version
```

Without `-connect`, the client looks for the server on the network. A client
that is not in the server's layout takes a free side of it.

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
graphical interface beyond the settings window on Windows. The protocol is its own
and has not been audited by a third party.

## Documentation

| Document | What is in it |
|---|---|
| [Architecture](docs/architecture.md) | The packages, what each layer owns, and how a keystroke travels end to end |
| [Protocol](docs/protocol.md) | The handshake, the frame format, and every message on the wire |
| [Configuration](docs/configuration.md) | Every key of `pointerdeck.yaml`, with defaults |
| [Discovery](docs/discovery.md) | mDNS, why a client finds a server, and the networks where it fails |
| [Permissions](docs/permissions.md) | macOS Accessibility, Windows hooks and elevation, the lock screen |
| [Releasing](docs/releasing.md) | Publishing a version, and the state of code signing |
| [Development](docs/development.md) | Building, testing, debugging, and the traps specific to input hooks |

## License

[MIT](LICENSE)
