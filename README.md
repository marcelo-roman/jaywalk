# Jaywalk

One mouse and keyboard to share between machines. A simple and secure
alternative to Synergy, Barrier and Input Leap.

[![CI](https://github.com/marcelo-roman/jaywalk/actions/workflows/ci.yml/badge.svg)](https://github.com/marcelo-roman/jaywalk/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/marcelo-roman/jaywalk)](https://github.com/marcelo-roman/jaywalk/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

The pointer leaves a screen by its edge and arrives on the next one, and
whatever you type follows it. On Windows, so does what you copy, and files go
from one machine to the other. It runs on Windows and macOS, and Linux machines
can be controlled too. It is one binary and one config file, and the connection
is always encrypted.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/screens-dark.png">
  <img src="docs/images/screens-light.png" alt="The Jaywalk window on Windows, with the screen of a machine being dragged to its position">
</picture>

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

## What it does

- **Screens where you want them.** Every monitor shows its resolution and is drawn
  in proportion to the others. Drag them freely: they snap where the pointer
  crosses. Drag one far away to switch it off for a while.
- **Any machine can have the mouse and keyboard.** The one that has them is marked
  on the desk. Right-click another one to hand them over, with nothing to set up
  again.
- **Each machine its own way**: a name on the desk, the speed of the pointer and
  of the wheel, keys that trade places for a Mac, a hotkey that takes the pointer
  straight to it.
- **Add a machine with two clicks.** The window lists the machines on the network
  that have Jaywalk. The same code shows up on both screens, and the other
  machine only comes in after somebody accepts it there.
- **Delete a machine** and it is out: each one has a key of its own, so the others
  do not notice.
- **Finds the server** on the local network or in the DNS of your network. An
  address written by hand works too.
- **Copy on one, paste on the other**: text, images and files. Files can also be
  dropped on a screen in the window, or dragged to the edge of the screen.
  (Windows)
- **Shortcuts** to Remote Desktop, shared folders and SSH on each machine, to wake
  it up over the network, and to lock one or all of them. (Windows)
- **Types the same characters** when the two keyboards have different layouts:
  `ç` stays `ç` on a machine with an American keyboard. (Windows)
- **Pause** with a button or with `ctrl+alt+f11`, for a game or a full screen
  application. The pointer can also wait for two touches on the edge, or for Ctrl.
- **Updates itself** from the releases of this repository, or only tells you, or
  does nothing. (Windows, with the installer)
- **Light.** In the background it uses about 4 MB of memory, and almost no CPU.
- The window speaks English, Portuguese and Spanish.

## How it works

One machine is the **server**: the one with the real keyboard and mouse. It
watches input through a system hook — `SetWindowsHookEx` on Windows,
`CGEventTap` on macOS. While the pointer is on its own screen, it only watches.

When the pointer touches an edge that has a neighbour, the server starts
**swallowing** local input, hides the pointer, and sends every move, click and
key to the client on the other side. The client replays them with `SendInput`
on Windows, `CGEventPost` on macOS and `uinput` on Linux. The server's real
pointer stays parked in the middle of its screen the whole time; what moves is
the virtual position the server keeps inside the client's desktop.

Keys travel as **HID usages**, not as one platform's scancodes, together with the
character they make on the server. If the same key makes another character on the
other machine, the character wins. Shortcuts and games get the real key.

Traffic is sealed with AES-GCM. Each machine that you add gets a key of its own,
and nobody gets in without one. Otherwise, anyone on the same network could type
on your machine.

## Install

### Windows

Download the installer from the [latest release](https://github.com/marcelo-roman/jaywalk/releases/latest):
`x64` for most computers, `arm64` for Windows on ARM. It asks for an
administrator only to allow Jaywalk in the firewall.

1. Install it on all the machines. The installer asks what each one does: it has
   the mouse and keyboard, or it is controlled by another.
2. On the one that has the mouse and keyboard, click **Add machine**. It lists the
   others.
3. Check that both screens show the same code, accept on the other machine and
   confirm.
4. Drag the screen to the position it has on your desk.

What each machine does can change later, in the page Connection of the window.

The installers are not signed yet: Windows may show a SmartScreen warning. Hashes
are in `SHA256SUMS.txt`. A package for the Microsoft Store is being prepared.

### macOS

Requires [Go](https://go.dev/dl/) 1.27 or newer and the Apple command line
tools: `xcode-select --install`.

```bash
go install github.com/marcelo-roman/jaywalk/cmd/jaywalk@latest
```

Add the Mac on the machine that has the mouse and keyboard, and accept it here:

```bash
jaywalk pair      # shows the code and asks
jaywalk client
```

If the Mac is the one with the mouse and keyboard, there is no window to add the
others: `jaywalk keygen` makes a secret, and each machine needs a copy of that
file. [Configuration](docs/configuration.md#keys-and-the-secret) explains it.

The Mac asks for the Accessibility permission. `jaywalk doctor` says what is
missing, and [Permissions](docs/permissions.md) explains why.

### Linux

A Linux machine can be controlled, on Wayland and on X11. It cannot be the one
with the mouse and keyboard. Requires [Go](https://go.dev/dl/) 1.27 or newer.

```bash
go install github.com/marcelo-roman/jaywalk/cmd/jaywalk@latest
```

Give yourself the
[permission to create a mouse and a keyboard](docs/permissions.md#linux). Then run
`jaywalk pair`, add the machine on the one that has the mouse and keyboard, and run
`jaywalk client`.

## Use from the terminal

```bash
jaywalk server -c jaywalk.yaml  # a file like jaywalk.example.yaml; without -c, the one in the user config dir
jaywalk pair                    # waits to be added by a server, shows the code and asks
jaywalk client -name notebook   # without -name, the hostname is used
jaywalk discover                # servers that answered on the network
jaywalk doctor                  # what is configured, and whether the system allows reading input
jaywalk version
```

Without `-connect`, the client looks for the server on the network. A client
that is not in the server's layout takes a free side of it.

## Emergency exits

- **`ctrl+alt+f12`** brings the pointer back to the server. It works even with
  the pointer on another machine, because the server sees every key before
  passing it on. Configurable as `home_hotkey`.
- **`ctrl+alt+f11`** pauses: every machine keeps its own mouse, keyboard and
  clipboard until you press it again. Configurable as `pause_hotkey`.
- **`lock_hotkey`** pins the pointer to the screen it is on.
- A client that crashes, freezes or stops answering gives the pointer back on
  its own: the server pings every 2s and gives up after 8s.
- The pointer does not cross with a button held down, unless
  `switch_while_held` says otherwise.

## What it does not do

- The clipboard, the files, the window and the updates are only for Windows. On
  macOS and Linux there is the terminal and the config file, and a Mac that is the
  server cannot add machines with the code yet.
- A file dragged to the edge of the screen does not cross. Copy and paste it, or
  drop it on the screen of the other machine in the window.
- No TLS and no certificates: the keys are what the machines trust. The protocol
  is its own and has not been audited by a third party.

## Privacy

- No account and no server in the middle: your machines talk straight to each other.
- Anonymous usage statistics only if you say yes, and you can see
  [everything that is sent](docs/privacy.md).

## Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate
by [SignPath Foundation](https://signpath.org), as soon as the project is accepted.
The [policy](docs/code-signing.md) says what is signed and who approves it.

## Documentation

| Document | What is in it |
|---|---|
| [Architecture](docs/architecture.md) | The packages, what each layer owns, and how a keystroke travels end to end |
| [Protocol](docs/protocol.md) | The handshake, the frame format, and every message on the wire |
| [Configuration](docs/configuration.md) | Every key of `jaywalk.yaml`, with defaults |
| [Discovery](docs/discovery.md) | mDNS and DNS, why a client finds a server, and the networks where it fails |
| [Permissions](docs/permissions.md) | macOS Accessibility, Windows hooks and elevation, the lock screen, Linux `uinput` |
| [Privacy](docs/privacy.md) | Everything the program sends, and to whom |
| [Code signing](docs/code-signing.md) | What is signed, how, and how to check a file |
| [Releasing](docs/releasing.md) | Publishing a version, signing and the Microsoft Store |
| [Development](docs/development.md) | Building, testing, debugging, and the traps specific to input hooks |

## License

[MIT](LICENSE)
