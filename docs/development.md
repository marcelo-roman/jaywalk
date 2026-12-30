# Development

## Building

```bash
make build      # this machine
make windows    # jaywalk.exe, cross-compiled from anywhere
make mac        # on the Mac itself: needs cgo
make check      # vet, the linters and the tests
make sbom       # what the program is made of, in CycloneDX
```

`make check` needs [staticcheck](https://staticcheck.dev) and
[govulncheck](https://go.dev/doc/security/vuln/). The CI runs the same, and once a
week with no change at all, so a weakness found later in Go or in a dependency
does not wait for the next commit. `go.mod` names the version of Go that builds
the releases: raise it when govulncheck asks.

Windows cross-compiles from anywhere because it is all `syscall` with no C.
macOS does not: `internal/platform/mac.c` is real C against CoreGraphics, so
those five files are gated `//go:build darwin && cgo` and only a Mac can build
them. A `GOOS=darwin` build from elsewhere compiles the rest and silently skips
them — useful as a syntax check, not as proof.

## Testing

```bash
go test -race ./...
go test -cover ./...
```

Three layers, cheapest first:

**Unit, pure.** `geom`, `layout`, `hid`, `wire`, `config`, `setup` are tables and
arithmetic with no I/O. A bug here is cheapest to find, so this is where the
most tests live.

**Unit, with a fake device.** `internal/platform/fake` is a keyboard and mouse
made of channels. `internal/client` uses it to assert what a message replays as
— that a swapped key arrives swapped, that a modifier the client missed is
pressed before the key that needed it, that nothing is replayed before the
pointer has arrived.

**Integration, both halves over TCP.** `internal/server/server_test.go` and
`integration_test.go` start a real server on `127.0.0.1:0` and a real client
against it, both wired to fakes. They cross the pointer by moving into an edge
and assert what lands on the other side: crossings, typing, drags, the home and
lock hotkeys, a client that dies, a client with the wrong secret, discovery.

**The window.** `internal/gui/view_test.go` draws every page in every language, in
several sizes and scales, and checks that nothing leaves the window or covers
something else. To see it with the fonts of Windows, without opening a window:

```powershell
$env:JAYWALK_LOOK = "$env:TEMP"
go test ./internal/gui -run TestLook
```

**The clipboard of Windows** has a test that replaces what you copied, so it only
runs when asked: `$env:JAYWALK_CLIPBOARD = 1`.

What has no test is what cannot have one here: `internal/platform` proper, the
host of the window and the tray. Those are the OS.

**The installer.** `scripts/build-installer.ps1` builds it on Windows, with Go and
[Inno Setup 6](https://jrsoftware.org/isdl.php). `scripts/test-installer.ps1`
installs it in each role, updates it while it is open and uninstalls it. CI runs
both. The test refuses a machine that already has Jaywalk, so on your own
computer run it in Windows Sandbox:

```powershell
# Once, as administrator. It may ask to restart.
Enable-WindowsOptionalFeature -Online -All -FeatureName Containers-DisposableClientVM

./scripts/build-installer.ps1 -Version 0.0.0
./scripts/sandbox.ps1 -Version 0.0.0 -Test   # the automatic test
./scripts/sandbox.ps1 -Version 0.0.0         # the wizard, by hand
```

The sandbox is also a second machine: install it there as a client, run the
server on the computer, and cross the pointer into its window.

## Debugging in VS Code

`.vscode/launch.json` has a profile per role. On Windows, F5 works as is. On
macOS it does not, and the reason is worth knowing: `dlv` in `debug` mode
compiles a fresh binary into a temp directory on every run, so the Accessibility
grant never applies to the thing actually running.

The macOS profile therefore uses `mode: exec` over a binary built beforehand at
a fixed path:

```bash
make dev JAYWALK_SIGN=jaywalk-dev
```

That builds with `-gcflags "all=-N -l"` — no inlining, no optimisation, so
variables survive to the breakpoint — and signs with a stable identity. See
[Permissions](permissions.md) for why the identity matters.

## Traps specific to input hooks

**Do not breakpoint inside the Windows capture.** The `WH_MOUSE_LL` and
`WH_KEYBOARD_LL` callbacks have 300 ms (`LowLevelHooksTimeout`). Stop longer
than that and Windows removes the hook **without saying anything**: Jaywalk stays
alive, capturing nothing. It looks exactly like a bug in the capture logic and
it is the debugger.

**Breakpointing the client is safe.** A client only injects — no tap, no hook —
so stopping it freezes nothing. This is why debugging the client half is
comfortable on both platforms, and the server half is not.

On macOS the same shape of problem exists for the event tap: pausing inside the
tap callback with input grabbed means the keyboard is yours and the debugger's
at the same time. `home_hotkey` cannot save you there, because the process that
would handle it is the stopped one.

## The address of a variable given to the system

Go moves the stack of a goroutine when it grows, and a callback from Windows can
make it grow in the middle of a call. Write `uintptr(unsafe.Pointer(&m))` inside
the arguments of `Call` or `Syscall`: there the compiler keeps the variable where
it is. Stored in a variable first, the address goes stale, the system writes over
the memory of another goroutine, and the program ends minutes later somewhere
unrelated. `TestAddressesAreTakenInsideTheSystemCall` refuses the second form.

## Layout of the code

See [Architecture](architecture.md) for what each package owns. The rule that
keeps it honest: nothing under `internal/platform` reaches up, and the server
and client see it only through `Capture` and `Injector`.

## Style

No comments. What a reader needs belongs either in the name or in `docs/`. Code
that cannot be understood from its names is code to rewrite, not to annotate.
