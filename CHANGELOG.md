# Changelog

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions: [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.0] - 2026-12-29

First version. Jaywalk was called flit before, and the two do not talk to each other: update every machine at once.

### Added

- One mouse and keyboard for several Windows and macOS machines. The pointer crosses at the edge of the screen.
- Linux machines can be controlled, on Wayland and on X11.
- Traffic always encrypted with AES-256-GCM.
- Add machine: the window looks on the network for the machines that have Jaywalk. Both screens show the same code, the other machine accepts, and it gets a key of its own. `jaywalk pair` accepts on macOS and Linux.
- Delete a machine, connected or not. Its key stops working at once.
- Clients find the server on the local network or in the DNS of the network, or use an address written by hand.
- The server announces itself again when the network appears late or changes, as when Windows starts before the Wi-Fi or a notebook goes to another place.
- Window for Windows, light and dark, in English, Portuguese and Spanish. Every monitor shows its resolution, is drawn in proportion to the others and goes anywhere: it snaps where the pointer crosses. It also works with the keyboard and with screen readers.
- Connection page: change what the machine does, choose a server, write its address and its secret.
- Clipboard between Windows machines: text, images and files of up to 200 MB. What a password manager marks as private stays where it is.
- Files go to another Windows machine when they are dropped on its screen in the window, with progress and cancel.
- The same characters come out on Windows machines with another keyboard layout, with accents and AltGr.
- Pause, with a button, in the menu or with `ctrl+alt+f11`.
- Automatic updates on Windows, checked against `SHA256SUMS.txt`. They wait until nobody is using the other screens, and can only notify or be turned off.
- Settings page: start with Windows, language, clipboard, folder of the files, wait at the edge, protected corners and hotkeys.
- A machine that disconnects keeps its place in the arrangement, and the pointer passes over it to the next one.
- A new arrangement takes effect at once, and no machine disconnects.
- Media keys, and the extra keys of Brazilian and Japanese keyboards.
- Anonymous usage statistics, off until you say yes. The installer shows the privacy policy and asks. See [everything that is sent](docs/privacy.md).
- Package for the Microsoft Store, for x64 and ARM64. The Store updates it, and it keeps its settings in `%USERPROFILE%\.jaywalk`. The first time it opens, it copies the settings of the installed program.
- Installers for Windows on x64 and ARM64, in English, Portuguese and Spanish. They ask what the machine does, and copy the settings of flit.

[Unreleased]: https://github.com/marcelo-roman/jaywalk/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/marcelo-roman/jaywalk/releases/tag/v1.0.0
