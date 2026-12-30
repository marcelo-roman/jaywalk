# Changelog

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions: [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.1.0] - 2026-12-29

Protocol 2, compatible with 1.0.0. Update both machines to use the new keys.

### Fixed

- After Ctrl+Alt+Del, Win+L or a window opened as administrator, Ctrl, Alt or Win stayed pressed on the other machine, and every key became a shortcut.
- Right Shift, Num Lock, Ctrl+Pause and Alt+Print Screen of a Windows keyboard were not sent.
- Num Lock, Caps Lock and Scroll Lock had a different state on each machine. The number pad typed `End` and arrows instead of digits. Between Windows machines, the state is now the same.
- Keys sent without a scan code, as remapping programs do, were not sent.
- The window stopped updating after the Alt key was pressed.

### Added

- Key mapping for each machine: **Properties**, tab **Keyboard**, or `remap` in the settings file.
- Browser, mail, calculator and media player keys, `F21` to `F24`, and the Korean and Japanese language keys.
- Keys that Jaywalk does not know are sent by their scan code between Windows machines. The log shows the name to use in the key mapping.
- Print Screen, Scroll Lock, Pause, Insert and Menu on a controlled Mac.
- Connection problems show the cause, the steps to fix them and the related buttons.
- Progress of a file transfer, animated between the two screens.
- Tooltips on the icon buttons, with the hotkey.

### Changed

- New window layout. The side menu was removed and the screens use the full area. Connection, General and About are tabs in Settings.
- Error messages show the problem and the solution.
- Shorter and more direct texts in the window and in the installer, in the three languages.
- **Swap modifier keys** shows the names of the Mac keys: Ctrl ↔ Cmd, Alt ↔ Cmd, Ctrl ↔ Alt.

## [1.0.0] - 2026-12-29

First version. Jaywalk was called flit before, and the two do not talk to each other: update every machine at once.

### Added

- One mouse and keyboard for several Windows and macOS machines. The pointer crosses at the edge of the screen.
- Linux machines can be controlled, on Wayland and on X11.
- Traffic always encrypted with AES-256-GCM, with keys that are made for each connection and thrown away with it.
- Add machine: the window looks on the network for the machines that have Jaywalk. Both screens show the same code, the other machine accepts, and it gets a key of its own. `jaywalk pair` accepts on macOS and Linux.
- Delete a machine, connected or not. Its key stops working at once.
- The machine that has the mouse and keyboard is marked on the desk, and another one can take its place: right-click it and choose **Use the mouse and keyboard of this machine**. The other machines follow, and nobody is added again. A controlled machine can ask for it, and the one that has them allows or refuses.
- Right-click a screen to move it to a side, switch it off, rename it, lock it or delete it. `F2` renames.
- A screen dragged far from the others is switched off: it keeps its place, and the pointer does not go there until it is dragged back.
- Properties of each machine, with two clicks: its name on the desk, the speed of the pointer and of the wheel, the wheel the other way, same characters or same keys, keys that trade places for a Mac, a hotkey that takes the pointer straight to it, and its address.
- Shortcuts on each machine for Remote Desktop, shared folders and SSH, and to wake it up over the network.
- Lock one machine or all of them, and lock them together with this one.
- Clients find the server on the local network or in the DNS of the network, or use an address written by hand.
- The server announces itself again when the network appears late or changes, as when Windows starts before the Wi-Fi or a notebook goes to another place.
- Window for Windows, light and dark, in English, Portuguese and Spanish. Every monitor shows its resolution, is drawn in proportion to the others and goes anywhere: it snaps where the pointer crosses. It also works with the keyboard and with screen readers.
- Connection page: change what the machine does, choose a server, write its address and its secret.
- Clipboard between Windows machines: text, images and files of up to 200 MB. What a password manager marks as private stays where it is.
- Files go to another Windows machine when they are dropped on its screen in the window, with progress and cancel.
- Files dragged to the edge of the screen go to the machine on that side.
- The same characters come out on Windows machines with another keyboard layout, with accents and AltGr.
- Pause, with a button, in the menu or with `ctrl+alt+f11`.
- The pointer can wait for two touches on the edge, or for Ctrl, before it crosses.
- The menu of the notification area takes the pointer to each machine, brings it back, pauses and locks all of them.
- The keyboard layout that the other machines follow can be chosen, instead of the one of the window in use.
- Automatic updates on Windows, checked against `SHA256SUMS.txt`. They wait until nobody is using the other screens, and can only notify or be turned off.
- Settings page: start with Windows, language, clipboard, folder of the files, how the pointer crosses, keyboard layout and hotkeys.
- A machine that disconnects keeps its place in the arrangement, and the pointer passes over it to the next one.
- A new arrangement takes effect at once, and no machine disconnects.
- Media keys, and the extra keys of Brazilian and Japanese keyboards.
- Anonymous usage statistics, off until you say yes. The installer shows the privacy policy and asks. See [everything that is sent](docs/privacy.md).
- Package for the Microsoft Store, for x64 and ARM64. The Store updates it, and it keeps its settings in `%USERPROFILE%\.jaywalk`. The first time it opens, it copies the settings of the installed program.
- Installers for Windows on x64 and ARM64, in English, Portuguese and Spanish. They ask what the machine does, and copy the settings of flit.
- Each release lists what the program is made of, in `Jaywalk-<version>-sbom.cdx.json` ([CycloneDX](https://cyclonedx.org)).
- The log keeps to 4 MB, with the 4 MB before it in a second file.

### Changed

- A shared secret has at least 16 characters. A shorter one is refused, with a message that says so.
- The settings are read from the user config dir, or from the file named with `-c`. A `jaywalk.yaml` in the folder the program is started from is no longer read.
- Two machines cannot be called `name` and `name-2`: that is how the second monitor of `name` is called.

### Removed

- `jaywalk service install`, which flit had to reach the lock screen. It ran the whole program as the system, from a folder that the person can write to. `jaywalk service remove` still takes an old one away.

[Unreleased]: https://github.com/marcelo-roman/jaywalk/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/marcelo-roman/jaywalk/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/marcelo-roman/jaywalk/releases/tag/v1.0.0
