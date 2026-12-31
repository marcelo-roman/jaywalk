# Configuration

Jaywalk uses one YAML file. The same file can be copied to all machines: the server reads
the `server` section and each client reads the `client` section. On Windows, the window
edits this file.

## Location

1. `-c <path>`
2. The user config folder: `%AppData%\jaywalk\jaywalk.yaml` on Windows (`%UserProfile%\.jaywalk`
   in the Microsoft Store package, which uses only this folder),
   `~/Library/Application Support/jaywalk/jaywalk.yaml` on macOS
3. `~/.config/jaywalk/jaywalk.yaml`

The current folder is not used: a `jaywalk.yaml` in a downloads folder could otherwise
change the server and the secret.

An unknown key is an error, and the program shows the name of the file.

## Top level

| Key | Default | Meaning |
|---|---|---|
| `name` | the hostname | This machine's name in the layout |
| `secret_file` | `secret` in the user config dir | Path to the shared secret. A relative path is resolved beside the config file |
| `secret` | — | The shared secret. Prefer `secret_file`: anyone who reads this file can control the machines |
| `role` | — | `server` or `client`. Without it, a file with `listen`, `desk` or `screens` is a server |
| `language` | system language | Language of the window and the menu: `en`, `pt-BR` or `es` |
| `statistics` | — | `true` sends [anonymous usage statistics](privacy.md), `false` does not. Without it, nothing is sent and the window asks once |
| `notifications` | `true` | `false` hides the notifications that do not need an answer |
| `tour_seen` | `false` | `true` after the tour of the window was closed. With `false`, the tour opens by itself on a machine that is not set up |
| `invite_on`, `invited` | — | The day on which the window invites you to rate Jaywalk, and how many times you answered **Not now**. After two, or after you open one of the links, it does not ask again. Nothing is sent |
| `updates` | `auto` | `auto` installs new versions, `notify` shows a notification, `off` disables the check. Windows only, with the installer |
| `log_file` | — | Writes the log to this file instead of the terminal, including crash details |

The environment variable `JAYWALK_SECRET` has priority over both secret keys.

### Keys and secret

A machine is authorized in one of two ways:

| Method | Use | Where it is stored |
|---|---|---|
| Machine key | **Add machine** in the window, or `jaywalk pair`. Recommended | File `keys`, beside the secret, on both machines |
| Shared secret | Manual or automated setup. Created with `jaywalk keygen` and copied to each machine | File `secret` |

On Windows, the installer accepts the secret file with `/SECRETFILE=`. A secret has at
least 16 characters.

Removing a machine deletes its key and adds its name to `server.removed`, which also
blocks the name for the shared secret. A machine with a copy of the secret can still
connect with another name. In this case, create a new secret.

## `share:`

Windows only. Each machine has its own settings.

| Key | Default | Meaning |
|---|---|---|
| `clipboard` | `true` | Shares the clipboard. Files up to 200 MB |
| `files` | `true` | Accepts files from other machines |
| `folder` | the downloads folder | Destination of the received files. Existing files are not replaced |

The clipboard is sent when the pointer enters the other machine. Content marked as
private by a program, such as a password manager, is not sent.

## `server:`

| Key | Default | Meaning |
|---|---|---|
| `listen` | `:24801` | Address to listen on |
| `advertise` | `true` | Announces `_jaywalk._tcp` on the network. See [Discovery](discovery.md) |
| `edge_delay` | `0ms` | Time that the pointer must stay at the edge before it crosses |
| `switch_while_held` | `false` | Allows the pointer to cross with a mouse button pressed |
| `guard_corners` | `false` | Blocks the crossing at the corners of the screen |
| `double_tap` | `false` | Crosses only when the pointer touches the edge twice |
| `cross_with_ctrl` | `false` | Crosses only with Ctrl pressed |
| `lock_together` | `false` | Locks all machines when this one is locked |
| `keyboard_layout` | — | Keyboard layout used to calculate the characters sent, with the Windows identifier: `00000416` is Portuguese (Brazil ABNT). Without it, the layout of the active window |
| `lock_hotkey` | — | Locks the pointer to the current screen |
| `pause_hotkey` | `ctrl+alt+f11` | Pauses and resumes sharing. `off` disables it |
| `home_hotkey` | `ctrl+alt+f12` | Returns the pointer to the server. `off` disables it |
| `removed` | — | Removed machines. The shared secret does not accept them |
| `desk` | — | Position of each screen, written by the window |
| `machines` | — | Settings of each machine. See [`machines:`](#machines) |
| `screens` | — | Position of the screens by neighbor, for manual editing |

### `desk:`

```yaml
server:
  desk:
    desktop: {x: 0, y: 0, w: 1920, h: 1080}
    notebook: {x: 1920, y: 240, w: 1366, h: 768}
```

Each screen is a rectangle in physical pixels, regardless of the system scale. The pointer
goes to the nearest screen on the side where it leaves, even if the edges do not touch. A
screen without contact with others is moved to the nearest neighbor.

`off: true` disables a screen: it keeps its position and its key, and does not receive the
pointer. The window sets it when a screen is dragged far from the others.

`desk` and `screens` can be used together. A machine that is only in `screens` receives a
position. When the window saves, all positions are written to `desk`.

### `screens:`

```yaml
server:
  screens:
    mba:
      right: dell
    dell:
      down: studio
```

Declare each connection once. The opposite direction is added automatically: `dell` gets
`left: mba` and `studio` gets `up: dell`. A layout with an unreachable screen is an error.

The pointer enters at the same height at which it left, according to the positions of the
screens, and a few pixels inside the edge, to prevent an immediate return.

A new machine receives a free side of the server, and the position is saved to the file. A
disconnected machine keeps its position until it is removed.

### `machines:`

```yaml
server:
  machines:
    notebook:
      label: Living room
      hotkey: ctrl+alt+2
      pointer_speed: 1.5
      keyboard: physical
```

| Key | Default | Meaning |
|---|---|---|
| `label` | the name of the machine | Display name, up to 40 characters. Keys and other settings continue to use the machine name |
| `hotkey` | — | Moves the pointer to the center of this machine's screen |
| `pointer_speed` | `1` | Pointer speed, from `0.1` to `10` |
| `wheel_speed` | `1` | Wheel speed, from `0.1` to `10` |
| `reverse_wheel` | `false` | Reverses the scroll direction |
| `keyboard` | — | `physical` sends the key instead of the character. See [`keyboard:`](#keyboard) |
| `swap` | — | Swaps two modifiers: `ctrl-win`, `alt-win` or `ctrl-alt`. On a Mac, `win` is Cmd and `alt` is Option. With `ctrl-win`, Ctrl+C copies on the Mac |
| `remap` | — | Key mapping, as `key = key`, separated by commas. See [Key mapping](#key-mapping) |
| `address` | — | Address for Remote Desktop, shared folders and SSH. Without it, the address of the last connection |
| `last_address`, `hardware_address` | — | Written by the program: last IP address, and MAC address for Wake-on-LAN |

### Key mapping

```yaml
server:
  machines:
    notebook:
      remap: capslock = escape, f9 = printscreen, scan-e05f = f13
```

The first key is the one pressed. The second is the one that the machine receives. `remap` has priority over `swap`. In the window: **Properties** of the
machine, tab **Keyboard**.

| Keys | Names |
|---|---|
| Letters and digits | `a` to `z`, `0` to `9` |
| Function | `f1` to `f24` |
| Modifiers | `ctrl`, `shift`, `alt`, `meta` (Windows or Cmd), `rightctrl`, `rightshift`, `rightalt`, `rightmeta` |
| Editing | `enter`, `escape`, `backspace`, `tab`, `space`, `insert`, `delete`, `home`, `end`, `pageup`, `pagedown`, `up`, `down`, `left`, `right` |
| Symbols | `minus`, `equal`, `leftbracket`, `rightbracket`, `backslash`, `semicolon`, `quote`, `grave`, `comma`, `period`, `slash`, `iso` (the key beside the left Shift) |
| Locks and system | `capslock`, `numlock`, `scrolllock`, `printscreen`, `pause`, `menu`, `help` |
| Number pad | `kp0` to `kp9`, `kpenter`, `kpplus`, `kpminus`, `kpasterisk`, `kpslash`, `kpperiod`, `kpcomma`, `kpequal` |
| Media | `mute`, `volumeup`, `volumedown`, `play`, `stop`, `previous`, `next`, `media` |
| Applications | `browserhome`, `browserback`, `browserforward`, `browserstop`, `browsersearch`, `browserrefresh`, `browserfavorites`, `mail`, `computer`, `calculator` |
| Languages | `intl1` to `intl5`, `lang1` to `lang4` |
| Any other key | `scan-` and the scan code, as `scan-5a` or `scan-e05f`. The log shows this name the first time that the key is pressed |

The `Fn` key of a notebook is handled by the keyboard and is not sent to the
system. The key that `Fn` produces, such as volume or `Home`, is sent.

## `client:`

| Key | Default | Meaning |
|---|---|---|
| `connect` | `auto` | Address of the server, `host` or `host:port`, or several separated by commas. `auto` uses [discovery](discovery.md) |
| `server` | — | Name of the server, when more than one answers |
| `paired` | — | Server paired with this machine. Its key is used instead of the secret |
| `last` | — | Last address of that server, used when discovery fails |
| `reconnect` | `2s` | Interval between connection attempts |
| `keyboard` | — | `physical` reproduces the key instead of the character |
| `swap_keys` | — | Swaps keys on this client |

### `swap_keys:`

```yaml
client:
  swap_keys:
    meta: ctrl
    ctrl: meta
```

For a Mac keyboard that controls a Windows machine. It applies to both sides of the
keyboard and only to this client. To map `capslock`, `numlock` and `scrolllock`, use
`remap` on the server, because the server keeps these keys in the same state on both
machines.

### `keyboard:`

Between Windows machines with different layouts, the client types the character produced on
the server: `ç` is typed even if the client's keyboard does not have it. Shortcuts use the
key with the same letter. Keys without a character, such as the arrows, are sent as keys.

With `physical`, only the key position is sent. Use it for programs that read the key
position, such as some games and remote desktop programs.

With macOS or Linux on either side, the mode is always `physical`.

## Durations

`edge_delay` and `reconnect` use the Go duration format: `0ms`, `250ms`, `2s`.

## Hotkeys

Format: `ctrl+alt+f12`, `ctrl+shift+f11`. Modifiers: `ctrl`, `alt`, `shift`, `meta`. Windows
reserves `ctrl+alt+del` and `win+l`.
