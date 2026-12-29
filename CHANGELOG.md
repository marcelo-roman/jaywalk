# Changelog

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions: [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.0] - 2026-12-29

First version. Jaywalk was called flit before, and the two do not talk to each other: update every machine at once.

### Added

- One mouse and keyboard for several Windows and macOS machines. The pointer crosses at the edge of the screen.
- Linux machines can be controlled, on Wayland and on X11.
- Traffic always encrypted with AES-256-GCM, from a secret that the program creates.
- Clients find the server on the local network.
- Window for Windows, in English and Brazilian Portuguese, light and dark: place the screens with the mouse or the keyboard, see where the pointer is, and copy the address and the secret.
- A machine that disconnects keeps its place in the arrangement, and the pointer passes over it to the next one.
- A new arrangement takes effect at once, and no machine disconnects.
- Installers for Windows on x64 and ARM64, in English and Brazilian Portuguese. They create or ask for the secret, and copy the settings of flit.

[Unreleased]: https://github.com/marcelo-roman/jaywalk/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/marcelo-roman/jaywalk/releases/tag/v1.0.0
