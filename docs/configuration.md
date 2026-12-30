# Configuration

One file, copied unchanged to every machine. Each one reads the half that
matches the role it was started with, so there is nothing per-machine in it
except the name — and the name defaults to the hostname.

## Where it is looked for

1. `-c <path>`, if given
2. the user config dir — `%AppData%\jaywalk\jaywalk.yaml` on Windows (`%UserProfile%\.jaywalk`
   in the package of the Microsoft Store, which looks nowhere else),
   `~/Library/Application Support/jaywalk/jaywalk.yaml` on macOS
3. `~/.config/jaywalk/jaywalk.yaml`

The folder the program is started from is not looked at: a `jaywalk.yaml` that somebody
left in a folder of downloads would otherwise choose the server and the secret. To use a
file that is somewhere else, name it with `-c`.

Unknown keys are an error, not a shrug: a typo in a key name fails the load
naming the file, instead of silently doing nothing.

## Top level

| Key | Default | Meaning |
|---|---|---|
| `name` | the hostname | This machine's name in the layout |
| `secret_file` | `secret` in the user config dir | Path to the shared secret. A relative path is resolved beside the config file |
| `secret` | — | The secret inline. Convenient, and worse: anyone who reads the file can type on your machine |
| `role` | — | `server` or `client`. Without it, a file with `listen`, `desk` or `screens` belongs to a server |
| `language` | the one of the system | Language of the window and of the menu: `en`, `pt-BR` or `es` |
| `statistics` | — | `true` sends [anonymous usage statistics](privacy.md), `false` does not. Without it, nothing is sent and the window asks once |
| `updates` | `auto` | `auto` installs new versions, `notify` only tells you, `off` never looks. Only for the installed program on Windows |
| `log_file` | — | Append the log here instead of the terminal. When the program crashes, the reason goes here too |

`JAYWALK_SECRET` in the environment beats both secret keys.

### Keys and the secret

There are two ways to let a machine in:

- **Add machine** in the window of the server, or `jaywalk pair` on a machine with no
  window. Each machine gets a key of its own, in the file `keys` beside the secret,
  on both sides. This is the one to use.
- **The secret**, one for all, for machines that are set up by hand or by a script.
  `jaywalk keygen` makes it, and each machine needs a copy of the file. On Windows
  the installer takes it with `/SECRETFILE=`. One that a person types needs at least
  16 characters: a shorter one is refused, because whoever pretends to be the server
  could try guesses against it.

Deleting a machine throws its key away and writes its name in `server.removed`. From
then on the secret does not let that name in either. Whoever has a copy of the secret
can still come back with another name: if the machine is no longer yours, make a new
secret.

## `share:`

Only between Windows machines. Each machine decides for itself.

| Key | Default | Meaning |
|---|---|---|
| `clipboard` | `true` | What is copied here can be pasted there, and the other way around. Files go up to 200 MB |
| `files` | `true` | Whether other machines can send files to this one |
| `folder` | the downloads folder | Where those files go. A file never replaces another |

The clipboard follows the pointer: it is sent when the pointer enters the other
machine. What a program marks as private, as password managers do, is not sent.

## `server:`

| Key | Default | Meaning |
|---|---|---|
| `listen` | `:24801` | Address to listen on |
| `advertise` | `true` | Announce as `_jaywalk._tcp` so clients find this machine |
| `edge_delay` | `0ms` | How long the pointer must rest against an edge before it crosses |
| `switch_while_held` | `false` | Whether the pointer may cross with a button down. Off, so dragging a window to the edge does not throw it onto another machine |
| `guard_corners` | `false` | The pointer does not cross at the corners, where the close button and the start menu are |
| `double_tap` | `false` | The pointer only crosses when it touches the edge twice in a row |
| `cross_with_ctrl` | `false` | The pointer only crosses while Ctrl is held |
| `lock_together` | `false` | When this machine is locked, the others are locked too |
| `keyboard_layout` | — | The layout that turns the keys of this machine into characters for the others, as Windows names it: `00000416` is Portuguese (Brazil ABNT). Without it, the layout of the window in use |
| `lock_hotkey` | — | Pins the pointer to the screen it is on. Empty disables it |
| `pause_hotkey` | `ctrl+alt+f11` | Stops sharing, and starts again. `off` disables it |
| `home_hotkey` | `ctrl+alt+f12` | Calls the pointer back to the server. This is the way out when a client freezes. `off` disables it |
| `removed` | — | Machines that were deleted. The secret does not let them in |
| `desk` | — | The position of each screen, written by the window |
| `machines` | — | What is particular to each machine: see [below](#machines) |
| `screens` | — | The layout, easier to write by hand |

### `desk:`

```yaml
server:
  desk:
    desktop: {x: 0, y: 0, w: 1920, h: 1080}
    notebook: {x: 1920, y: 240, w: 1366, h: 768}
```

Every screen is a rectangle in real pixels, whatever the scale of the system is.
The pointer goes to the nearest screen on the side
where it leaves, even where the two edges do not meet. A screen that touches no
other is brought back beside its neighbour.

A screen with `off: true` is switched off: it keeps its place and its key, and the
pointer does not go there. That is what dragging a screen far from the others does
in the window.

`desk` and `screens` can live together: a machine that is only in `screens` gets
a place on the desk. When the window saves, everything goes to `desk`.

### `screens:`

```yaml
server:
  screens:
    mba:
      right: dell
    dell:
      down: studio
```

Each neighbourhood is stated once: the way back is filled in for you, so `dell`
gets `left: mba` and `studio` gets `up: dell` without being written. The server
refuses a layout where some screen cannot be reached at all.

The height at which the pointer leaves is the height at which it arrives,
proportional to both screens, so different resolutions line up instead of
clipping. It lands slightly inside the edge rather than glued to it — a couple
of pixels of jitter would otherwise bounce it straight back.

A machine that connects with a name nobody declared is given a free side next to
the server, and the layout is written back to the file. A machine that goes away
keeps its place, until you delete it in the window.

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
| `label` | the name of the machine | The name shown on the desk, up to 40 characters. The machine keeps its own name, which is the one that the keys and the other settings use |
| `hotkey` | — | Takes the pointer straight to this machine, to the middle of its screen |
| `pointer_speed` | `1` | How fast the pointer moves there, from `0.1` to `10` |
| `wheel_speed` | `1` | How much the wheel scrolls there, from `0.1` to `10` |
| `reverse_wheel` | `false` | The wheel scrolls the other way there |
| `keyboard` | — | `physical` sends the same key instead of the same character, as [in the client](#keyboard) |
| `swap` | — | `ctrl-win`, `alt-win` or `ctrl-alt`: the two keys trade places there. For a Mac, where `win` is Cmd and `alt` is Option: with `ctrl-win`, Ctrl+C copies on the Mac |
| `remap` | — | Keys that act as another key on this machine, as `key = key`, separated by commas. See [Key mapping](#key-mapping) |
| `address` | — | The address for Remote Desktop, shared folders and SSH. Without it, the one that the machine connected from |
| `last_address`, `hardware_address` | — | Written by the program: where the machine was the last time, and the address of its network card, for waking it up |

### Key mapping

```yaml
server:
  machines:
    notebook:
      remap: capslock = escape, f9 = printscreen, scan-e05f = f13
```

The first key is the one on the keyboard. The second is the one that the machine
receives. `remap` has priority over `swap`. In the window: **Properties** of the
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
| `connect` | `auto` | Address of the server, host or host:port, or several separated by commas. `auto` looks on the network and in the DNS instead |
| `server` | — | Which server to look for, when more than one answers |
| `paired` | — | The server that added this machine. Its key is used instead of the secret |
| `last` | — | The address of that server the last time, for when it does not show up on the network |
| `reconnect` | `2s` | How long to wait before dialling again |
| `keyboard` | — | `physical` replays the same key instead of the same character |
| `swap_keys` | — | Swap keys as they are replayed |

### `swap_keys:`

```yaml
client:
  swap_keys:
    meta: ctrl
    ctrl: meta
```

Useful when the keyboard is a Mac one and the machine is Windows. It applies to
both sides of the keyboard, and it happens on the client, at replay time, so
each machine can have a different mapping from the same server. Map `capslock`,
`numlock` and `scrolllock` with `remap` on the server, not here: the server keeps
these three keys in the same state on both machines.

### `keyboard:`

The character decides when the two layouts are different: `ç` typed on the server
is `ç` on the client, even if no key of the client has it. Shortcuts use the key
that has the same letter. Keys that make no character, such as the arrows, are
always the same key. With `physical`, the client only knows the position of the
key, as if the keyboard were plugged into it. Programs that read the position,
such as some games and remote desktops, may need it.

It works between Windows machines. With macOS or Linux on either side, the key is
always the physical one.

## Durations

`edge_delay` and `reconnect` take Go duration strings: `0ms`, `250ms`, `2s`.

## Hotkeys

`ctrl+alt+f12`, `ctrl+shift+f11`. Modifier names are `ctrl`, `alt`, `shift`,
`meta`. `ctrl+alt+del` and `win+l` can never be captured on Windows — they
belong to the system.
