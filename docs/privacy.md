# Privacy

**English** · [Português](privacy.pt-BR.md) · [Español](privacy.es.md)

Jaywalk has no account and no ads. The mouse, the keyboard, the clipboard and the files go straight from one of your machines to the other, encrypted, and never pass through a server of ours or of anybody else.

What it knows stays on your computer, in `%APPDATA%\jaywalk`, or in `%USERPROFILE%\.jaywalk` if you installed it from the Microsoft Store. The package of the Store copies the settings of the installed program the first time it opens. Uninstalling leaves this folder, which has the keys of your machines: delete it if you do not need it anymore.

## Usage statistics

They are **off until you say yes**. The installer asks, or the window asks once, and everything works the same whatever you answer. Change your mind at any time in **Settings > Anonymous usage statistics**: turning it off also discards what was waiting to be sent. Only the program with a window, on Windows, has them.

They answer three questions: how many people use Jaywalk, which features are worth improving, and which problems happen out there.

### Everything that is sent

| Event | Details | Values |
| --- | --- | --- |
| `app_opened` | `role`: what the machine does | `server`, `client` |
| `page_opened` | `page`: the page of the window | `screens`, `connection`, `settings`, `about` |
| `action` | `action`: what you did; `outcome`: how it ended | `machine_added`, `machine_deleted`, `files_sent`, `files_pasted`, `paused`, `role_changed`, `updated`; `done`, `failed`, `cancelled` |
| `in_use` | `machines`: how many are connected, once a day | `1` to `5`, where 5 is 5 or more |
| `problem` | `problem`: the kind of the problem, without its message | `no_server`, `many_servers`, `server_silent`, `wrong_secret`, `other_version`, `not_accepted`, `stopped`, `update_failed`, `settings_failed` |

Each event also has its time, the versions of Jaywalk and of Windows, the language of the window and a random number that lives in memory and changes every time Jaywalk opens.

### What is never sent

What you type, where the mouse goes, what you copy, the names and the contents of files, the names and the addresses of your machines, keys and secrets, error messages, an identifier of you or of your computer.

### Where it goes

To [Aptabase](https://aptabase.com), an open source service made for private statistics, on servers in the European Union. It works out the country and the region from the address of the connection and does not keep the address. To count how many people used the program in a day, it turns the address into a code with a secret that changes every day and is then deleted: after that, the code cannot be linked to you, nor to any other day. The events are kept for up to 5 years and, as nobody can tell whose they are, they cannot be deleted one by one. See its [privacy policy](https://aptabase.com/legal/privacy).

The code is in [internal/stats](../internal/stats). A test fails if an event is missing from this page. The program that you build from the source code has no key, so it neither asks nor sends anything.

## Other connections

| To | When | Why |
| --- | --- | --- |
| Your other machines | While Jaywalk is open | To share the mouse, the keyboard, the clipboard and the files |
| The local network | While Jaywalk is open | The machine that has the mouse announces its name, so that the others find it. Turn it off in **Connection > Show up on the network** |
| The DNS of your network | When a machine looks for the server | To find a server that your company or you registered there |
| GitHub | Every 12 hours, unless you turn off the updates. Never in the package of the Microsoft Store | To find and download new versions |

GitHub counts how many times each installer was downloaded. That number is public and has nothing about who downloaded it. The Microsoft Store gives the author its own numbers of installs and failures, under the [privacy statement of Microsoft](https://privacy.microsoft.com/privacystatement).

## Questions

[Open an issue](https://github.com/marcelo-roman/jaywalk/issues).
