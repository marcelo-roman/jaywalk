# Jaywalk

One mouse and keyboard to share between machines. A simple and secure
alternative to Synergy, Barrier and Input Leap.

[![CI](https://github.com/marcelo-roman/jaywalk/actions/workflows/ci.yml/badge.svg)](https://github.com/marcelo-roman/jaywalk/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/marcelo-roman/jaywalk)](https://github.com/marcelo-roman/jaywalk/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

The mouse and keyboard of one computer control the others. Move the pointer to the
edge of the screen and it goes to the next machine. The keyboard follows the
pointer. Between Windows machines, Jaywalk also shares the clipboard and files.

- Server: Windows and macOS. Client: Windows, macOS and Linux.
- Encrypted connection, directly between the machines. No account.
- One executable and one settings file.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/screens-dark.png">
  <img src="docs/images/screens-light.png" alt="Jaywalk window with three machines: a server, a connected client and a disconnected client">
</picture>

## Terms

| Term | Meaning |
|---|---|
| Server | The machine with the physical mouse and keyboard |
| Client | A machine controlled by the server |

## Features

| Feature | Description | Systems |
|---|---|---|
| Guided tour | An animated tour shows how Jaywalk works and sets up the machine. Open it again with **How it works** | Windows |
| Quick actions | Clipboard, received files, lock and administrator windows, on the main page and in the menus | Windows |
| Screen arrangement | Drag each screen to its position. Monitors are drawn to scale, with their resolution | Windows |
| Add a machine | The window lists the machines on the network. A 6-digit code confirms the connection on both | All. The server must be Windows |
| Remove a machine | Each machine has its own key. Removing one does not affect the others | Windows |
| Change the server | Right-click a machine and choose **Set as server**. No new pairing | Windows |
| Clipboard | Text, images and files, up to 200 MB | Windows |
| File transfer | Drop files on a machine in the window, or drag them to the edge of the screen | Windows |
| Keyboard layouts | Types the same character when the layouts are different: `ç` is `ç` on a US keyboard | Windows |
| Key mapping | Swap Ctrl and Cmd for a Mac, or map any key to another, for each machine | All |
| Pointer and wheel | Speed and scroll direction for each machine | All |
| Hotkeys | Go to a machine, return to the server, pause, lock the pointer to a screen | All |
| Remote access | Opens Remote Desktop, shared folders and SSH. Wake-on-LAN. Locks one or all machines | Windows |
| Discovery | Finds the server with mDNS or DNS, or uses a fixed address | All |
| Updates | Automatic, notify only, or off | Windows |
| Languages | English, Portuguese and Spanish | Windows |

## How it works

1. The server reads the mouse and keyboard with a system hook: `SetWindowsHookEx`
   on Windows, `CGEventTap` on macOS.
2. When the pointer reaches an edge with a neighbor, the server blocks local input
   and sends each event to the client.
3. The client reproduces the events with `SendInput` on Windows, `CGEventPost` on
   macOS and `uinput` on Linux.

Keys are sent as HID usages, which are the same on every system, with the character
that they produce on the server. If the client's layout produces a different
character, the client types the character. Shortcuts always use the key.

Messages are encrypted with AES-256-GCM. A connection without a valid key is
closed. [Protocol](docs/protocol.md) has the details.

## Install

### Windows

Run this in PowerShell to download and open the installer:

```powershell
irm https://marceloroman.com.br/jaywalk/install.ps1 | iex
```

Or download it from the [latest release](https://github.com/marcelo-roman/jaywalk/releases/latest):
`x64` for most computers, `arm64` for Windows on ARM.

1. Install Jaywalk on every machine. In the installer, choose **Server** on the
   machine with the mouse and keyboard, and **Client** on the others.
2. On the server, click **Add machine** and choose a machine from the list.
3. Check that both screens show the same code. Accept on the client and confirm on
   the server.
4. Drag the screen to its position.

To change the role later: **Settings > Connection**.

The installer asks for an administrator only to create the firewall rule. The
installers are not signed yet, and Windows may show a SmartScreen warning. The
hashes are in `SHA256SUMS.txt`.

### macOS

Requires [Go](https://go.dev/dl/) 1.27 or later and the Apple command line tools
(`xcode-select --install`).

```bash
go install github.com/marcelo-roman/jaywalk/cmd/jaywalk@latest
```

To use the Mac as a client, run these commands and add it on the server:

```bash
jaywalk pair      # shows the code and asks for confirmation
jaywalk client
```

To use the Mac as the server, create a secret with `jaywalk keygen` and copy the
file to each machine. See [Keys and secret](docs/configuration.md#keys-and-secret).

macOS requires the Accessibility permission. `jaywalk doctor` shows what is missing.
See [Permissions](docs/permissions.md#macos).

### Linux

Client only, on Wayland and X11, x64 and ARM64.

```bash
curl -fsSL https://marceloroman.com.br/jaywalk/install.sh | sh
```

1. Allow access to [`/dev/uinput`](docs/permissions.md#linux). The script offers to do it.
2. Run `jaywalk pair` and add the machine on the server.
3. Run `jaywalk client`.

### Install scripts

- The scripts download the files of the release from GitHub and verify their SHA-256.
  Source: [install.sh](scripts/install.sh) and [install.ps1](scripts/install.ps1).
- On Linux, the program goes to `~/.local/bin`, without `sudo`. To remove it,
  delete `~/.local/bin/jaywalk`.
- To update, run the command again. On Windows, Jaywalk also updates itself.
- Settings: `JAYWALK_VERSION` installs a specific version. `JAYWALK_FOLDER` changes the
  folder on Linux. On Windows, `JAYWALK_ROLE`, with `server` or `client`,
  installs without the wizard.
- Version 1.0.1 has no file for macOS, so `install.sh` does not work there yet.

## Command line

```bash
jaywalk server -c jaywalk.yaml  # without -c, uses the file in the user config folder
jaywalk pair                    # waits for a server and shows the code
jaywalk client -name notebook   # without -name, uses the hostname
jaywalk discover                # lists the servers on the network
jaywalk doctor                  # checks the settings and the system permissions
jaywalk keygen                  # creates a shared secret
jaywalk version
```

## Hotkeys

| Hotkey | Action | Setting |
|---|---|---|
| `Ctrl+Alt+F12` | Returns the pointer to the server | `home_hotkey` |
| `Ctrl+Alt+F11` | Pauses and resumes sharing | `pause_hotkey` |
| Not set | Locks the pointer to the current screen | `lock_hotkey` |
| Not set | Goes to a machine | `hotkey` of each machine |

If a client stops responding for 8 seconds, the pointer returns to the server.

## Limitations

- The window, the clipboard, file transfer and updates are available only on Windows.
- A macOS server cannot add machines with the code. It uses the shared secret.
- The UAC prompt and the lock screen do not accept input from another machine. See
  [Permissions](docs/permissions.md#windows).
- Windows blocks Jaywalk in the windows of programs that run as administrator until you
  allow it on that machine. See [Permissions](docs/permissions.md#administrator-windows).
- The `Fn` key is handled by the keyboard and is not sent.
- The protocol has not been audited by a third party.
- Key input on macOS is covered by automated tests only.

## Privacy

- The machines communicate directly. No data goes through an external server.
- Anonymous usage statistics are off by default.
  [Privacy](docs/privacy.md) lists the data sent.

## Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate
by [SignPath Foundation](https://signpath.org), after the project is accepted. See
the [code signing policy](docs/code-signing.md).

## Documentation

| Document | Content |
|---|---|
| [Configuration](docs/configuration.md) | Settings file: keys, defaults and examples |
| [Permissions](docs/permissions.md) | Permissions and limits of macOS, Windows and Linux |
| [Discovery](docs/discovery.md) | mDNS, DNS and network problems |
| [Privacy](docs/privacy.md) | Data sent by the program |
| [Architecture](docs/architecture.md) | Packages, data flow and design decisions |
| [Protocol](docs/protocol.md) | Handshake, pairing, frames and messages |
| [Development](docs/development.md) | Build, tests and debugging |
| [Releasing](docs/releasing.md) | Release process, signing and Microsoft Store |
| [Code signing](docs/code-signing.md) | What is signed and how to verify a file |

## Contributing

See [Contributing](CONTRIBUTING.md) for the rules: fork, pull request and squash merge.
Participants must follow the [code of conduct](CODE_OF_CONDUCT.md). Report
vulnerabilities as described in [Security](SECURITY.md).

## License

[MIT](LICENSE)
