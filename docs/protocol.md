# Protocol

Each client opens one TCP connection for the mouse and keyboard, and a second one for
the clipboard and files. Both are encrypted. The implementation is in `internal/wire`.

## Handshake

Both sides send 21 bytes and read the 21 bytes of the other side:

```
 0      3  4        5                     20
┌────────┬──┬─────────────────────────────┐
│ "PDCK" │ 2│  16 random bytes (nonce)    │
└────────┴──┴─────────────────────────────┘
  magic   version
```

The magic is `PDCK` for a machine that has a key, and `JWPR` for a machine in
[pairing](#pairing). A different magic closes the connection. A different version fails
with `ErrVersion`, which contains both versions.

Both sides then send an X25519 public key created for this connection and calculate the
shared value (`dh`). The conversation is the hash of the data exchanged so far, with the
client data first:

```
conversation = SHA-256("jaywalk session v2" ‖ client greeting ‖ server greeting
                       ‖ client public key ‖ server public key)
c2s = HKDF-SHA256(dh ‖ key, conversation, "jaywalk v2 client to server")
s2c = HKDF-SHA256(dh ‖ key, conversation, "jaywalk v2 server to client")
```

Each direction has its own AES-256-GCM key, so a frame cannot be returned to its sender.
The machine key authenticates the machine. The X25519 keys provide forward secrecy: a
recorded connection cannot be decrypted later with the machine key.

There are no certificates. A machine with the key is trusted, so the key files have
permission `0600`.

A false server receives one frame that can be used to test guesses of the key. For this
reason, a shared secret typed by a user must have at least 16 characters. Secrets and
keys created by Jaywalk have 256 bits.

Rules for keys:

- The client does not identify its key. The server tests the known keys with the first
  frame, and the key that decrypts it identifies the machine.
- A machine can use only the name linked to its key.
- The shared secret accepts any name that has no key and was not removed.
- An unknown key closes the connection.
- A key with fewer than 32 characters is ignored.

Rules for names: the additional monitors of `laptop` are named `laptop-2`, `laptop-3` and
so on. A machine named `laptop-2` is refused with `Refused` if `laptop` is registered, and
the opposite also applies.

The server accepts 64 simultaneous connections without authentication and closes the
others.

## Pairing

A machine without a key searches for servers and connects to each one. It does not need
an open port. This connection accepts only the messages below, and has no access to the
mouse, the keyboard or the files.

Both sides exchange X25519 public keys, and the rest of the conversation is encrypted.
This protects against passive listening. The code protects against an attacker between the
two machines:

```
server                                         machine
  Here  ───────────────  name, version  ─────────────── Here
  Invite ── SHA-256 of a random number A ──▶
         ◀──────────── random number B ──────────────── Nonce
  Nonce ─────────── random number A ───────▶   checks A against the Invite
  code = f(conversation, A, B)                 code = f(conversation, A, B)
         ◀──────── the user accepted ────────────────── Consent
  the user confirmed that the codes match
  Grant ─────────── the new key ───────────▶   stores the key
         ◀───────────────────────────────────────────── Kept
```

The conversation is the hash of both greetings and both public keys. The code has six
digits, taken from the hash of the conversation, A and B.

An attacker between the machines has one conversation with each side, so the two screens
show different codes. The attacker cannot choose numbers that produce the same code: A is
fixed before B is known, and B is sent before A is revealed. The probability of equal
codes is one in a million for each attempt, and a machine accepts one invitation every 3
seconds. Numbers that do not have exactly 32 bytes end the pairing.

Limits:

- A client connected to its server, and a server with other machines, refuse invitations
  without showing them.
- The request shows the address of the server.
- A server keeps at most 32 machines waiting, and two for each address.
- A name that is waiting cannot be used by another address.

The key has 256 bits and is different for each machine. If `Kept` does not arrive, the
server discards the key.

## Frames

```
┌───────────┬──────────────────────────────────┐
│ uint32 BE │  AES-GCM(ciphertext ‖ 16B tag)   │
│  length   │                                   │
└───────────┴──────────────────────────────────┘
```

The length is the size of the encrypted body, at most 64 KiB. The nonce is not sent: each
side calculates it from its frame counter. A lost or reordered frame fails authentication
and closes the connection. TCP already guarantees the order.

`SetNoDelay(true)` is enabled to reduce latency.

## Messages

The first byte of the plaintext is the type.

| # | Message | Direction | Carries |
|---|---|---|---|
| 1 | `Hello` | client → server | name, desktop rect, version, one rect per monitor, keyboard layout |
| 2 | `Welcome` | server → client | the server's name, and a ticket for the second connection |
| 3 | `Enter` | server → client | absolute landing point, the rect the pointer may walk in, and the state of Caps Lock, Num Lock and Scroll Lock when the server knows it |
| 4 | `Leave` | server → client | none. The pointer returns to the server |
| 5 | `Mouse` | server → client | absolute X, Y |
| 6 | `Button` | server → client | button number, pressed or released |
| 7 | `Wheel` | server → client | DX, DY |
| 8 | `Key` | server → client | HID usage, or `0x8000` + scan code (`0x0100` for extended) for a key without one, up or down, modifier state, the character and whether it is a dead key |
| 9 | `Reset` | server → client | release all pressed keys and buttons |
| 10 | `Ping` | server → client | a stamp |
| 11 | `Pong` | client → server | the same stamp |
| 12 | `Bye` | either | end of the connection |
| 13 | `Layout` | server → client | the arrangement as text, one screen per line |
| 14 | `MouseRel` | server → client | relative DX, DY |
| 15 | `Pos` | client → server | final position of the pointer |
| 16 | `State` | client → server | whether the client is paused |
| 17 | `Share` | client → server | name and ticket; the first message of a second connection |
| 18 | `Offer` | either | the start of a transfer: what it is, its size and the names |
| 19 | `Answer` | either | accepted, or the reason for the refusal |
| 20 | `Chunk` | either | up to 32 KB of a transfer |
| 21 | `Done` | either | the end of a transfer, or the reason it stopped |
| 22 | `Removed` | server → client | this machine was removed and its key is not valid |
| 23 | `Here` | either | pairing: name, version and whether it is a server |
| 24 | `Invite` | server → machine | pairing: the hash of the number of the server |
| 25 | `Nonce` | either | pairing: a random number |
| 26 | `Consent` | machine → server | pairing: accepted or refused. From the server to a client: the request to be the server was refused |
| 27 | `Grant` | server → machine | pairing: the new key, and the port of the server |
| 28 | `Kept` | machine → server | pairing: the key was stored |
| 29 | `Lead` | server → client | this client becomes the server: the arrangement, the settings of each machine and the keys of the others |
| 30 | `Ready` | client → server | the port in use, or the reason for the failure |
| 31 | `Moved` | server → client | the server changed: name and address of the new one |
| 32 | `Ask` | client → server | request to be the server |
| 33 | `Lock` | server → client | lock the session of this machine |
| 34 | `Refused` | server → client | connection refused, with the reason: `1` is a name conflict with a monitor of another machine, which is included |

Unknown messages are ignored, and fields added after the first version are optional.
Different versions of Jaywalk with the same protocol version work together.

### The arrangement

`Layout` is text with one item on each line:

```
aos 0 0 1920 1080 desktop        a screen: marks, x, y, width, height, name
o 1920 240 1366 768 notebook
x 4000 900 1280 800 studio
n Living room<TAB>notebook       the display name of a machine
m 0 0 1920 1080 desktop          a monitor of the server, if it has more than one
```

Marks: `a` has the pointer, `o` connected, `p` paused, `s` server, `x` disabled, `-` none.
Unknown lines are ignored.

### Modifiers in `Key`

The usage identifies the key. `Mods` contains the modifiers pressed on the server. Before
reproducing a key, the client compares its own state with `Mods` and corrects it. A lost
key event does not leave a modifier pressed.

### Character in `Key`

The same key produces different characters in different layouts. The server sends the key
and the character. If the client's layout produces the same character, the client
reproduces the key. Otherwise, it types the character.

### Second connection

TCP delivers data in order. In a single connection, a file would delay mouse events. The
ticket is random, belongs to one client and confirms that the second connection comes from
the same machine as the first.

### `Mouse`, `MouseRel` and `Pos`

- `Mouse` contains the absolute position calculated by the server.
- `MouseRel` contains the movement reported by the device, without acceleration. The
  client applies its own sensitivity.
- `Pos` contains the real position on the client. It can differ from the calculated one if
  a monitor was disconnected or the system limited the coordinate.

The client sends `Pos` when the pointer is at an edge and, elsewhere, at most every 50 ms.
This limits the traffic of mice with a 1000 Hz rate.

Movements waiting in the queue are combined into one. A movement without others in the
queue is sent immediately. The order between movements, keys and buttons is kept.

### Changing the server

A client can become the server without a new pairing:

```
old server                     new server                            other clients
  Lead ── the plan ─────────▶  stores the plan and starts listening
       ◀───────────── Ready ─  the port, or the reason for the failure
  Moved ──────────────────────────────────────────────────────────▶  connect to the new server
  becomes a client
```

The plan contains the arrangement, the settings of each machine and the keys of the other
machines. The new server accepts each machine with its current key. The key between the
old and the new server is kept.

`Lead` and `Moved` are accepted only from the current server, in the encrypted connection.
The other clients authenticate the new server with their own keys.

The new server validates the plan before changing anything. Invalid names, keys, secrets,
addresses or hotkeys, or an arrangement without the machine itself, are refused with the
reason in `Ready`. If `Ready` contains an error or does not arrive in 10 seconds, nothing
changes.

The old server keeps the keys of the other machines. To revoke them, remove that machine
and pair the others again.

A client requests the change with `Ask`. A user allows or refuses it on the server. A
refusal is sent as `Consent`, and new requests from the same machine are ignored for one
minute.

### Connection check

The server sends `Ping` every 2 seconds. A client that does not answer for 8 seconds is
disconnected, and the pointer returns to the server.
