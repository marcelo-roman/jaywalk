# Architecture

Jaywalk is one executable with two roles, and a small helper for Windows. `jaywalk server` captures the physical
keyboard and mouse. `jaywalk client` reproduces the events that the server sends.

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
  internal/layout                   │        position of the screens
  internal/geom                     │        rectangles and edges
        │                           │
        └──── internal/platform ────┘        hooks and injection
```

| Package | Responsibility | Depends on |
|---|---|---|
| `internal/geom` | Rectangles, sides, and the calculation of the exit and entry points | nothing |
| `internal/layout` | The desk: a rectangle for each screen, neighbors and snapping | `geom` |
| `internal/hid` | The key tables: HID usage ↔ Windows virtual key ↔ macOS keycode ↔ Linux key code | nothing |
| `internal/wire` | Sealed frames, every message type, and the rules for machine names | `hid` |
| `internal/platform` | Capture, injection, monitors, characters of each keyboard layout, cursor confinement, per OS | `geom`, `hid` |
| `internal/assist` | The helper for administrator windows: remote capture and injection through a local pipe | `platform`, `geom`, `hid` |
| `internal/mdns` | mDNS responder and browser, for `_jaywalk._tcp` only | nothing |
| `internal/finder` | List of the servers found with mDNS and DNS | `mdns`, `config` |
| `internal/clipboard` | Monitors, reads and writes the Windows clipboard | nothing |
| `internal/share` | The second connection: clipboard and files | `wire`, `clipboard` |
| `internal/update` | Finds a release, verifies it and runs the installer | `config` |
| `internal/stats` | Usage statistics, only with consent | nothing |
| `internal/edition` | Detects the Microsoft Store package, and its startup task | Windows only |
| `internal/pair` | Pairing: machines waiting, the code, and delivery of the key | `wire`, `finder` |
| `internal/server` | Selects the screen that receives input, and controls the crossing | `wire`, `layout`, `geom`, `hid`, `platform`, `mdns`, `config` |
| `internal/client` | Receives and reproduces events | `wire`, `hid`, `geom`, `platform`, `finder` |
| `internal/config` | `jaywalk.yaml`, secrets, hotkeys and key mapping | `layout`, `geom`, `hid`, `edition` |
| `internal/setup` | Changes to the settings file, one at a time, and the plan of a server change | `config`, `layout`, `geom`, `reach`, `wire` |
| `internal/gui`, `internal/tray` | The Windows settings window and the notification area | `setup`, `config`, `i18n`, `menu` and the packages they display |
| `internal/menu` | Windows menus: screen and notification area | Windows only |
| `internal/reach` | Opens Remote Desktop, shared folders and SSH. Wake-on-LAN | nothing |
| `internal/i18n` | Interface texts in English, Portuguese and Spanish | nothing |

Packages under `internal/platform` do not import the server, the client or the
window. The server and the client use the `Capture` and `Injector` interfaces, which
allows tests without a desktop.

## Path of a key

1. The user presses a key on the server. The system hook calls the capture thread in
   `internal/platform`.
2. The capture creates a `platform.Event` with an `hid.Usage`. It does not contain a
   character or a scan code.
3. `internal/server` selects the destination. With the pointer on the server, the
   event goes to the local system unchanged. With the pointer on a client, the event
   is blocked and converted to a `wire.Key`, with the character that the key produces
   on the server.
4. `internal/wire` encrypts the message with AES-GCM and writes one frame.
5. The client decrypts the frame. `internal/platform` converts the usage to a key of
   that system. If the key produces a different character there, the client types the
   character.

A crossing sends `wire.Enter` to the new screen and `wire.Leave` to the previous one.
The pointer enters at the same height at which it left, in desk coordinates.

## Administrator windows

Windows blocks input between a normal program and a window with more rights. Giving the
right to all of Jaywalk would stop files from being dragged to it, and would expose the
network code. Therefore only `cmd/jaywalk-input` gets it.

1. Jaywalk creates a pipe with a random name and opens the helper: with `uiAccess` from
   `Program Files`, or as administrator when the user allows it.
2. Each side checks which program is at the other end of the pipe.
3. `internal/assist` gives the server a `Capture` and the client an `Injector` that use
   the pipe. The helper runs the hooks, so it knows if the mouse is held without asking
   Jaywalk, and answers Windows in time.
4. If either program closes, the pipe closes. The helper releases the mouse and the keys
   and exits. Jaywalk continues with its own capture and injection.

`uiAccess` works only in a signed file in `Program Files`, opened with `ShellExecute`.

## Clipboard and files

Clipboard and files use a second connection, so that a large file does not delay the
mouse. The client opens it with a ticket received in the first connection. Both ends
run the same code (`share.Node`). The server forwards transfers between clients.

The clipboard is sent when the pointer enters a machine, if it changed. Files are
written with a temporary name and renamed when complete. A received name cannot leave
the destination folder or replace an existing file.

Limits checked before writing:

- The sizes in the file list match the announced total.
- At most 100,000 entries.
- At most 200 MB through the clipboard.
- 256 MB of free disk space after the transfer.
- 8 simultaneous transfers from each machine.

Only the server requests the files copied on a machine. Clients ignore this request
from any other machine.

All machines in an arrangement share the clipboard. Content copied on one machine is
available on the machine where the pointer enters.

Files dragged from another program to the edge of the screen go to the machine on
that side. Windows does not allow a drag operation to continue on another machine.
The server detects the pointer against the edge with the button pressed, and opens a
narrow window there that receives the files. They are saved in the files folder of the
other machine.

## Changing the server

The server can change while the program is running:

1. The server sends the plan to the new server: arrangement, settings of each machine
   and keys of the other machines.
2. The new server starts listening.
3. The previous server informs the other clients and becomes a client.

Each machine keeps its key, so no pairing is required. If the new server does not
answer in 10 seconds, nothing changes. A client can request the change, and a user
allows or refuses it on the server. See `cmd/jaywalk/handover.go` and
[Protocol](protocol.md#changing-the-server).

## Settings of each machine

`server.machines` contains the settings of each machine: display name, pointer and
wheel speed, keyboard mode, key mapping, hotkey and address. The server applies them
before sending (`server/treatment.go`), so the client needs no configuration.
`internal/reach` uses the address to start programs that are part of Windows.

## Updates

The program checks the latest GitHub release every 12 hours, downloads the installer
and verifies it with `SHA256SUMS.txt`. The installer runs in silent mode when the
window is closed, no transfer is active and the pointer has been on the server for two
minutes. An installer that fails is not tried again. Copies that were not installed by
the installer only show the link.

`SHA256SUMS.txt` comes from the same release as the installer. It detects a corrupted
download, but not a release published by an attacker with access to the repository. The
[attestation](releasing.md#attestation) identifies the commit and the workflow that
built each file. `updates: notify` and `updates: off` disable automatic installation.

## Statistics

`stats.Recorder` records events only with the user's consent. Event values are constants
in `event.go`: user text, names and error messages are never included. Events stay in
memory and are sent once a minute. Withdrawing consent discards the pending events. The
service key is added in the release build, so a program built from source sends
nothing. [Privacy](privacy.md) lists every event, and a test checks the list.

## Microsoft Store package

The installer and the MSIX package contain the same code. `internal/edition` detects
which one is running.

| | Installer | Package | Reason |
|---|---|---|---|
| Settings | `%APPDATA%\jaywalk` | `%USERPROFILE%\.jaywalk` | Windows deletes the `AppData` content of a package when it is uninstalled, including the keys |
| Start with Windows | `Run` key of the registry | Startup task in the manifest, off by default | The registry of a package is private. A task disabled in Task Manager can only be enabled in Windows, so the window opens the Windows settings |
| New versions | Installed from GitHub | Installed by the Store | Store policy |
| Firewall | A rule for the local network, as administrator | Rules in the manifest, without a prompt | A manifest cannot limit a rule to the local network |

On the first start, the package copies the settings, the secret and the keys of the
installed program. After that, the two copies are independent. Only one can run at a
time.

## Simulated platform

`internal/platform/fake` simulates a keyboard and a mouse with channels. It allows
tests with a real server and a real client without a desktop. A test presses keys,
moves the pointer to an edge and checks the events received on the other side. See
`internal/server/server_test.go`.

```bash
go test -race ./...
```

## Window

The window uses the design of [Distrodeck](https://github.com/marcelo-roman/distrodeck),
implemented in Go without cgo. It has two parts:

| Part | Files | Responsibility |
|---|---|---|
| Drawing | `view.go`, `top.go`, `desk.go`, `trouble.go`, `pages.go`, `sheet.go`, `properties.go`, `motion.go`, `canvas.go`, `theme.go` | Draws pixels in memory and lists the interactive areas. Independent of the system and tested on all of them |
| Host | `*_windows.go` | Copies the pixels to the screen and receives input |

The host keeps a native Windows button over each interactive area. The button draws
nothing: it provides keyboard navigation, focus and screen reader support. Text fields
are native controls.

Text is rendered by GDI at four times the size and reduced to a mask, which gives smooth
edges at any scale. The background is kept between frames because it is the slowest
part to draw.

### Layout

- **Screens** fill the window. The connection status, **Add machine**, **How it works**,
  **Pause** and **Settings** are buttons at the top.
- **The bar at the bottom** shows the selected machine and its actions, a transfer in
  progress, or a message. With nothing selected, it shows the quick actions
  (`quick.go`).
- **The tour** (`tour.go`) covers the window. Each step has an animated scene. It leaves
  out the steps that do not apply to the machine, and a pairing request goes over it.
- **Settings** has five tabs: Connection, General, Privacy, Diagnostics and About.
- **Diagnostics** (`diagnosis.go`) turns the status and a scan of the network into
  findings. The report uses only their fixed keys, so it has no names or addresses.
- **A connection problem** replaces the screens with a card (`trouble.go`): cause,
  steps to fix it and the related buttons.

### Animations

`motion.go` controls all animations. A value has a target and moves to it. The host
draws one frame for each monitor refresh while a value is moving, and none when all
values are stopped. With animations disabled in Windows, values change immediately.

### Screens

- A disconnected machine keeps its position until the user removes it. The pointer
  passes over it to the next screen on that side.
- A screen released near the others snaps to the nearest edge. A shadow shows the
  position during the drag.
- A screen released far from the others is disabled: it keeps its position, is drawn in
  gray and does not receive the pointer.
- The context menu (`context_windows.go`) opens with the right button or the Menu key.
  Properties (`properties.go`) open with a double-click or Enter. `F2` renames.

## Server pointer while a client is in use

The server keeps the local pointer in a fixed position and centers it again only when it
approaches the edge of the desktop. Moving it on every event would add a `user32` call
to the hook up to 1000 times a second, which causes visible delay. Only the relative
movement is used, so the precision does not change.

On Windows, the pointer is moved to the fixed position only after it is hidden. A
transparent window over the desktop hides it when Windows requests the cursor shape.
Without this order, the cursor appears for an instant in the center of the screen. If
Windows does not request the shape in 50 ms, the pointer is moved anyway.
