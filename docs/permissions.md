# Permissions

Jaywalk reads and generates mouse and keyboard input. Each system controls this access
in a different way.

## macOS

Jaywalk requires the **Accessibility** permission: System Settings → Privacy &
Security → Accessibility. Without it, the program shows a message and exits.

macOS links the permission to the **code signature** of the executable:

| Signature | Command | After a new build |
|---|---|---|
| Ad hoc | `make mac` | The permission is lost. Remove the old entry with the minus button and add the new one |
| Self-signed certificate | `make dev JAYWALK_SIGN=jaywalk-dev` | The permission is kept |

To create the certificate: Keychain Access → Certificate Assistant → Create a
Certificate, type **Code Signing**, self-signed. See
[Development](development.md#debugging-in-vs-code).

## Windows

No permission is required, except to control the windows of programs that run as
administrator. Windows has these limits:

| Situation | Effect | Solution |
|---|---|---|
| A program running as administrator has the focus on the server | Windows does not report input to Jaywalk: the pointer does not cross and keys are not sent | [Allow administrator windows](#administrator-windows) on the server |
| A program running as administrator has the focus on the client | The program does not accept the input | [Allow administrator windows](#administrator-windows) on the client |
| `Ctrl+Alt+Del` and `Win+L` | Windows handles them before any program. Keys held at that moment are released on the client | None. This is a Windows security feature |
| Files dragged from Explorer to Jaywalk running as administrator | Windows blocks the operation | Do not run Jaywalk as administrator. Allow administrator windows instead |

### Administrator windows

Windows blocks a normal program from reading or sending input while a program with more
rights has the focus. Jaywalk itself stays a normal program. A small second program,
`jaywalk-input.exe`, gets the additional right. It only reads and sends mouse and
keyboard input. It has no network access code, no window and no settings, and it closes
with Jaywalk.

Each machine needs its own permission:

| Edition | How | Windows asks |
|---|---|---|
| Signed installer | Select **Control administrator windows** in the installer. It copies the helper to `Program Files`, where Windows gives it the `uiAccess` right | Once, during the installation |
| Microsoft Store, and installers that are not signed | Click the notification that Jaywalk shows when an administrator window has the focus, or select **Control administrator windows** in the menu of the notification area. The helper runs as administrator | Each time Jaywalk opens and you allow it |

If you refuse, Jaywalk continues to work with all other windows. It shows the
notification once for each program.

With this permission, the mouse and keyboard of the server also control the
administrator windows of the clients. Any program that controls Jaywalk on that machine
can do the same. Do not allow it on a machine where this is not acceptable.

The helper accepts orders only from the Jaywalk that opened it, through a local pipe with
a random name that other users and other machines cannot open. The signed helper also
verifies that this Jaywalk is signed by the same publisher.

### Lock screen

The lock screen and the UAC prompt use a separate desktop that is not accessible to
normal programs. Input from another machine does not reach them. Unlock the machine with
its own keyboard or with Remote Desktop.

Access to that desktop requires a system service. Jaywalk does not have one, because a
service that runs the whole program with system privileges allows privilege escalation.
`jaywalk service remove` removes the service installed by versions before 1.0.0.

## Linux

Linux machines can only be **clients**. `jaywalk server` exits with a message.

The client creates a virtual mouse and keyboard with `/dev/uinput`, on Wayland and X11.
By default, only root can open this file. This rule gives access to the user of the
active session:

```bash
echo 'KERNEL=="uinput", SUBSYSTEM=="misc", OPTIONS+="static_node=uinput", TAG+="uaccess"' \
  | sudo tee /etc/udev/rules.d/60-jaywalk.rules
sudo udevadm control --reload
sudo udevadm trigger --name-match=uinput
```

The rule applies to all programs of that user. To revoke the access, delete the file.

The mouse sends absolute positions, so the acceleration of the desktop has no effect.
The screen size comes from the graphics card. With more than one monitor, Jaywalk
considers them side by side, because the kernel does not report their positions.

A board in USB gadget mode is also supported: if `/dev/hidg0` exists, the client sends
the input to the computer connected to the board by USB.
