# Configuration

One file, copied unchanged to every machine. Each one reads the half that
matches the role it was started with, so there is nothing per-machine in it
except the name — and the name defaults to the hostname.

## Where it is looked for

1. `-c <path>`, if given
2. `./jaywalk.yaml`, then `./jaywalk.yml`
3. the user config dir — `%AppData%\jaywalk\jaywalk.yaml` on Windows,
   `~/Library/Application Support/jaywalk/jaywalk.yaml` on macOS
4. `~/.config/jaywalk/jaywalk.yaml`

Unknown keys are an error, not a shrug: a typo in a key name fails the load
naming the file, instead of silently doing nothing.

## Top level

| Key | Default | Meaning |
|---|---|---|
| `name` | the hostname | This machine's name in the layout |
| `secret_file` | `secret` in the user config dir | Path to the shared secret. A relative path is resolved beside the config file |
| `secret` | — | The secret inline. Convenient, and worse: anyone who reads the file can type on your machine |
| `log_file` | — | Append the log here instead of the terminal. When the program crashes, the reason goes here too |

`JAYWALK_SECRET` in the environment beats both secret keys.

## `server:`

| Key | Default | Meaning |
|---|---|---|
| `listen` | `:24801` | Address to listen on |
| `advertise` | `true` | Announce as `_jaywalk._tcp` so clients find this machine |
| `edge_delay` | `0ms` | How long the pointer must rest against an edge before it crosses |
| `switch_while_held` | `false` | Whether the pointer may cross with a button down. Off, so dragging a window to the edge does not throw it onto another machine |
| `lock_hotkey` | — | Pins the pointer to the screen it is on. Empty disables it |
| `home_hotkey` | `ctrl+alt+f12` | Calls the pointer back to the server. This is the way out when a client freezes |
| `screens` | — | The layout |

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
the server, and the layout is written back to the file.

## `client:`

| Key | Default | Meaning |
|---|---|---|
| `connect` | `auto` | Address of the server, host or host:port. `auto` looks on the network instead |
| `server` | — | Which server to look for, when more than one answers |
| `reconnect` | `2s` | How long to wait before dialling again |
| `swap_keys` | — | Swap keys as they are replayed |

`monitor:` is accepted by the parser but nothing reads it yet.

### `swap_keys:`

```yaml
client:
  swap_keys:
    meta: ctrl
    ctrl: meta
```

Useful when the keyboard is a Mac one and the machine is Windows. It applies to
both sides of the keyboard, and it happens on the client, at replay time, so
each machine can have a different mapping from the same server.

## Durations

`edge_delay` and `reconnect` take Go duration strings: `0ms`, `250ms`, `2s`.

## Hotkeys

`ctrl+alt+f12`, `ctrl+shift+f11`. Modifier names are `ctrl`, `alt`, `shift`,
`meta`. `ctrl+alt+del` and `win+l` can never be captured on Windows — they
belong to the system.
