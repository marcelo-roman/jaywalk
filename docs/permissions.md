# Permissions

Reading and injecting input is the privileged part. Each OS gates it
differently, and the failure modes look nothing alike.

## macOS

Jaywalk needs **Accessibility**: System Settings → Privacy & Security →
Accessibility, then switch the binary on. Without it, `jaywalk` says so and exits
rather than running deaf.

The grant is bound to the binary's **code signature**, which is the detail that
costs the most time. With an ad-hoc signature (`codesign -s -`, what `make mac`
does), the requirement the system stores is the hash of the file itself. Every
rebuild is a different hash, so every rebuild is a stranger, and the permission
has to be granted again — often after removing the stale entry with the minus
button, because two entries with the same name cannot be told apart by eye.

With a **self-signed certificate** instead, the stored requirement becomes the
identifier plus the certificate leaf, and it survives rebuilds. Make one once
in Keychain Access → Certificate Assistant → Create a Certificate, as a
self-signed code signing certificate, then:

```bash
make dev JAYWALK_SIGN=jaywalk-dev
```

See [Development](development.md) for how that fits the debug loop.

## Windows

Nothing to grant, but two limits are structural:

**Windows does not deliver mouse and keyboard events to an ordinary process while
an elevated window has the focus.** On the server, with Task Manager or a program
opened as administrator in front, the pointer does not cross and the keys are not
sent. On a client, an elevated window does not accept the keys. To use Jaywalk
with these windows, run it as administrator on that machine.

**`ctrl+alt+del` and `win+l` can never be intercepted.** They are the secure
attention sequence; the OS handles them before any hook runs. This is a
security property, not a gap to work around. The keys held at that moment are
released on the other machine.

The same rule stops files: Windows does not let you drag from Explorer to a
program that runs as administrator.

### The lock screen

The lock screen and the question that asks for an administrator live on a
separate, secure desktop that ordinary processes cannot touch. The mouse and
keyboard of another machine do not get there: unlock a machine with its own
keyboard, or with Remote Desktop.

Reaching that desktop takes a process of the system inside the session of
whoever is at the machine. flit had `jaywalk service install` for it, which ran
the whole program as the system, window included, from a folder that the person
can write to: a way for anyone at the machine to become the system. It is out
until it is a small process of its own, installed where only an administrator
writes. `jaywalk service remove` takes away one that was installed before.

## Linux

A Linux machine is always a **client**: there is no capture, and `jaywalk server`
refuses.

The client asks the kernel for a mouse and a keyboard of its own through
`/dev/uinput`, so it works the same on Wayland and on X11. Only root can open
that file by default. This rule gives it to whoever is sitting at the machine:

```bash
echo 'KERNEL=="uinput", SUBSYSTEM=="misc", OPTIONS+="static_node=uinput", TAG+="uaccess"' \
  | sudo tee /etc/udev/rules.d/60-jaywalk.rules
sudo udevadm control --reload
sudo udevadm trigger --name-match=uinput
```

Any program of that person can then type and click, which is what the rule is
for. Delete the file to take it back.

The mouse sends positions instead of movements, and the acceleration of the
desktop does not touch them. The size of the screen comes from the graphics
card. With more than one monitor, Jaywalk takes them as side by side,
because only the desktop knows where each one is.

A board in USB gadget mode is a different kind of client: with `/dev/hidg0`
present, it replays onto the machine it is plugged into, because there it *is*
the keyboard and mouse.
