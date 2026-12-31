# Changelog

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions: [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.1.0] - 2026-12-31

### Added

- On Windows, an animated tour shows how Jaywalk works. It opens once on a machine that is not set up, and at the end it sets the role of the machine and leads to **Add machine**. To see it again, click **How it works** at the top of the window or in the menu of the notification area.
- On Windows, quick actions on the main page: share the clipboard, open the shared files, lock all machines and control administrator windows.
- On Windows, **Copy install command** on the main page, to install Jaywalk on the other machine.
- On Windows, a right-click on the background of the main page opens a menu on the clients too, with more functions. The menu of the notification area sends files, opens the shared files, shares the clipboard and opens the settings.
- On Windows, **Diagnostics** checks the network, the firewall, the machines, the versions and the permissions, and shows how to fix each problem. The report has no names or addresses.
- On Windows, after the first machine is added, Jaywalk asks if it should also control administrator windows.
- On Windows, the **Privacy** page has the permissions, the notifications, the statistics, the report of problems and the documents. The usage statistics moved from General to this page, and count the two new pages.
- On Windows, a setting turns off the notifications that do not need an answer.
- [Terms of use](docs/terms.md), and buttons to give a star on GitHub or rate Jaywalk in the Microsoft Store.
- On Windows, after a week of use, the main page invites you to rate Jaywalk or contribute. **Not now** postpones it for 30 days, and the second time ends it.
- On Windows, the **Files** page lists the files sent and received, opens them and shows them in Explorer. The list stays on the machine, has the last 200 files and can be cleared. **Received files** in the menus opens this page.

### Changed

- On Windows, the buttons at the top of the window show their names, and **About** is on the main page.

### Fixed

- On Windows, the second half of a double click does not press a button that takes the place of the first one, such as **Lock all**.
- On Windows, a new installation without settings waits to be added. Before, it stopped, and the server did not show it in the list.
- On Windows, the mouse and keyboard also work with the windows of programs that run as administrator, on the server and on the clients. Jaywalk asks for permission when it finds one. See [Permissions](docs/permissions.md#administrator-windows).
- On Windows, the notifications of Jaywalk appear, such as the one about a new version. Windows discarded them because of the size of the icon.

## [1.0.1] - 2026-12-30

### Added

- Installation with one command, without Go: `curl -fsSL https://marceloroman.com.br/jaywalk/install.sh | sh` on Linux, and `irm https://marceloroman.com.br/jaywalk/install.ps1 | iex` on Windows.
- Files for Linux in the release, for x64 and ARM64.

### Fixed

- On a Windows server, the pointer no longer jumps to the middle of the screen when it returns from another machine.
- On a Windows server, the pointer no longer goes on to a second machine by itself when it returns from the first one.
- On Windows, the settings are stored even when another program, such as an antivirus, is reading the file at that moment.

## [1.0.0] - 2026-12-29

First version. Replaces flit, the previous name of the project. The two are not compatible: update all machines.

### Mouse and keyboard

- One mouse and keyboard for several machines. Server on Windows and macOS. Client on Windows, macOS and Linux (Wayland and X11).
- The pointer crosses at the edge of the screen. Optional: delay, second touch, or Ctrl.
- Same characters on Windows machines with different keyboard layouts, including accents and AltGr.
- Media, browser, application and language keys, and `F13` to `F24`. Between Windows machines, unknown keys are sent by their scan code.
- Caps Lock, Num Lock and Scroll Lock have the same state on all Windows machines.
- Keys held during Ctrl+Alt+Del, Win+L or a change to a window running as administrator are released on the other machine.
- Settings for each machine: pointer and wheel speed, scroll direction, swap of Ctrl, Alt and Cmd, key mapping, and a hotkey to go to it.
- Pause with a button, in the menu, or with `Ctrl+Alt+F11`. `Ctrl+Alt+F12` returns the pointer to the server.

### Window

- Screens in scale, with the resolution of each monitor. Drag a screen to its position. The change takes effect without disconnecting.
- A disconnected machine keeps its position. A screen dragged far from the others is disabled.
- Context menu for each screen: position, properties, name, lock, set as server, disable and delete.
- Connection problems show the cause, the steps to fix them and the related buttons.
- Light and dark themes. English, Portuguese and Spanish. Keyboard navigation and screen reader support.
- Notification area menu: go to a machine, return, pause and lock all.

### Machines

- **Add machine** lists the machines on the network. Both screens show the same code, and each machine receives its own key. On macOS and Linux, use `jaywalk pair`.
- **Delete** revokes the key of a machine.
- Change of server without a new pairing. A client can request it.
- Discovery with mDNS or DNS, or a fixed address.
- Remote Desktop, shared folders, SSH and Wake-on-LAN. Lock one or all machines.

### Clipboard and files (Windows)

- Text, images and files up to 200 MB. Content marked as private is not sent.
- Files dropped on a screen in the window, or dragged to the edge of the screen, go to the other machine, with progress and cancel.

### Security

- AES-256-GCM encryption, with temporary X25519 keys for each connection.
- Shared secret for manual setup, with at least 16 characters.
- No system service. `jaywalk service remove` removes the one installed by flit.
- Anonymous usage statistics, off by default. See [Privacy](docs/privacy.md).

### Installation

- Windows installers for x64 and ARM64, which copy the settings of flit. Microsoft Store package.
- Automatic updates on Windows, verified with `SHA256SUMS.txt`. Options: automatic, notify or off.
- List of components of each release, in [CycloneDX](https://cyclonedx.org) format.

[Unreleased]: https://github.com/marcelo-roman/jaywalk/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/marcelo-roman/jaywalk/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/marcelo-roman/jaywalk/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/marcelo-roman/jaywalk/releases/tag/v1.0.0
