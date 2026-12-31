# Development

## Building

```bash
make build      # this machine
make windows    # jaywalk.exe, from any system
make mac        # requires a Mac and cgo
make check      # vet, the linters and the tests
make sbom       # list of components, in CycloneDX format
```

`make check` requires [staticcheck](https://staticcheck.dev) and
[govulncheck](https://go.dev/doc/security/vuln/). CI runs the same checks on every change
and once a week, to detect vulnerabilities published after the last change. The Go version
in `go.mod` builds the releases. Update it when govulncheck reports a problem in Go.

The Windows build uses only `syscall`, without C. The macOS build uses CoreGraphics in
`internal/platform/mac.c`: the files with `//go:build darwin && cgo` compile only on a Mac.
On another system, `GOOS=darwin` checks the syntax of the other files only.

## Installing a change

To test a change on real machines without a release. The settings stay.

```bash
make install                              # this Linux or Mac, in ~/.local/bin
make install-windows                      # the Windows of this computer, from WSL
make install-remote HOST=user@machine     # another Windows, by SSH. Accepts several: HOST="a b"
make install-remote HOST=... ARCH=arm64   # Windows on ARM
```

`cp .env.example .env` and fill it in, to run `make install-remote` without `HOST`.

To see what a new user sees, such as the tour, use `make install-windows-clean` or
`make install-remote-clean`. Jaywalk opens without settings and without pairings. The
settings go to `%APPDATA%\jaywalk-saved`, and `make restore-windows` or
`make restore-remote` returns them.

The Windows commands replace the programs in `%LOCALAPPDATA%\Programs\Jaywalk` and open
Jaywalk again. Install it once with the installer, which creates the firewall rule. The
version is the date, so the updates do not replace it: to go back, run the installer.

`install-remote` requires the same user signed in to Windows, and the SSH server, once, in
PowerShell as administrator:

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0
Set-Service sshd -StartupType Automatic; Start-Service sshd
```

## Testing

```bash
go test -race ./...
go test -cover ./...
```

| Tests | Scope |
|---|---|
| Unit | `geom`, `layout`, `hid`, `wire`, `config`, `setup`: calculations without I/O |
| Unit with a simulated device | `internal/client` with `internal/platform/fake`: keys, modifiers and pointer reproduced for each message |
| Integration | `internal/server`: a real server and a real client over TCP on `127.0.0.1`, with simulated devices. Covers crossings, typing, drags, hotkeys, disconnection, wrong secret and discovery |

### Window

`internal/gui/view_test.go` draws every page in every language, size and scale, and checks
that no element is outside the window or over another. To save the pictures with Windows
fonts:

```powershell
$env:JAYWALK_LOOK = "$env:TEMP"
go test ./internal/gui -run TestLook
```

### Clipboard

The Windows clipboard test replaces the copied content, so it runs only with
`$env:JAYWALK_CLIPBOARD = 1`.

### Without automated tests

The system layer of `internal/platform`, the window host and the notification area.

### Installer

`scripts/build-installer.ps1` builds the installer on Windows, with Go and
[Inno Setup 6](https://jrsoftware.org/isdl.php). `scripts/test-installer.ps1` installs it in
each role, updates it while it is running and uninstalls it. CI runs both. The test does not
run on a machine with Jaywalk installed. On your computer, use Windows Sandbox:

```powershell
# Once, as administrator. Windows may request a restart.
Enable-WindowsOptionalFeature -Online -All -FeatureName Containers-DisposableClientVM

./scripts/build-installer.ps1 -Version 0.0.0
./scripts/sandbox.ps1 -Version 0.0.0 -Test   # automated test
./scripts/sandbox.ps1 -Version 0.0.0         # manual installation
```

The sandbox also works as a second machine: install Jaywalk in it as a client and run the
server on the computer.

## Debugging in VS Code

`.vscode/launch.json` has a profile for each role. On Windows, press F5.

On macOS, `dlv` in `debug` mode creates a new executable in a temporary folder on each run,
and the Accessibility permission does not apply to it. The macOS profile uses `mode: exec`
with an executable built in a fixed path:

```bash
make dev JAYWALK_SIGN=jaywalk-dev
```

This command disables optimizations (`-gcflags "all=-N -l"`) and signs with a fixed
identity. See [Permissions](permissions.md#macos).

## Debugging input hooks

- **Windows, server:** do not use breakpoints in the capture. The `WH_MOUSE_LL` and
  `WH_KEYBOARD_LL` callbacks have a limit of 300 ms (`LowLevelHooksTimeout`). Above it,
  Windows removes the hook without an error, and Jaywalk stops receiving input.
- **macOS, server:** do not use breakpoints in the event tap callback. The keyboard stays
  blocked, and `home_hotkey` does not work because the process is stopped.
- **Client, all systems:** breakpoints are safe. The client does not capture input.

## Pointers in system calls

Use `uintptr(unsafe.Pointer(&m))` only inside the arguments of `Call` or `Syscall`. Go can
move the stack of a goroutine during a Windows callback, and only this form keeps the
address valid. An address stored in a variable can become invalid and corrupt memory.
`TestAddressesAreTakenInsideTheSystemCall` checks this rule.

## Code organization

See [Architecture](architecture.md). Packages under `internal/platform` do not import the
server, the client or the window. The server and the client use only the `Capture` and
`Injector` interfaces.

## Repository rules

[Contributing](../CONTRIBUTING.md) lists the rules. The rulesets in `.github/rulesets`
enforce them. To apply a change made in a file:

```bash
gh api repos/marcelo-roman/jaywalk/rulesets --jq '.[] | "\(.id) \(.name)"'
gh api -X PUT repos/marcelo-roman/jaywalk/rulesets/<id> --input .github/rulesets/main.json
```

## Style

The code has no comments. Names describe the behavior, and `docs/` contains the design
decisions.
