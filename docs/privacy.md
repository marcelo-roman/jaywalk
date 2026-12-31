# Privacy

**English** · [Português](privacy.pt-BR.md) · [Español](privacy.es.md)

Jaywalk has no account and no ads. The mouse, keyboard, clipboard and file data goes directly from one machine to the other, encrypted, without an external server.

The settings, the secret, the keys and the log stay on your computer, in `%APPDATA%\jaywalk`, or in `%USERPROFILE%\.jaywalk` with the Microsoft Store package. On the first start, the package copies the settings of the installed program. This folder is not removed when you uninstall Jaywalk. It contains the keys of your machines: delete it if you no longer need it.

## Usage statistics

Statistics are **off by default**. The installer or the window asks once. All features work with both answers. To change the choice: **Settings > Privacy > Anonymous usage statistics**. Disabling it also discards the data waiting to be sent. Only the Windows program with a window has statistics.

Purpose: number of users, most used features and most frequent problems.

### Data sent

| Event | Details | Values |
| --- | --- | --- |
| `app_opened` | `role`: role of the machine | `server`, `client` |
| `page_opened` | `page`: page of the window | `screens`, `connection`, `settings`, `privacy`, `diagnostics`, `about`, `files` |
| `action` | `action`: action performed; `outcome`: result | `machine_added`, `machine_deleted`, `files_sent`, `files_pasted`, `paused`, `role_changed`, `updated`; `done`, `failed`, `cancelled` |
| `in_use` | `machines`: number of connected machines, once a day | `1` to `5`, where 5 means 5 or more |
| `problem` | `problem`: type of problem, without the message | `no_server`, `many_servers`, `server_silent`, `wrong_secret`, `other_version`, `not_accepted`, `stopped`, `update_failed`, `settings_failed` |

Each event also contains the time, the versions of Jaywalk and Windows, the language of the window and a random number. The number stays in memory and changes each time Jaywalk starts.

### Data never sent

Typed text, pointer position, clipboard content, file names and content, machine names and addresses, keys and secrets, error messages, and any identifier of the user or the computer.

### Destination

[Aptabase](https://aptabase.com), an open source statistics service, on servers in the European Union. Aptabase uses the connection address to determine the country and region, and does not store the address. To count daily users, it converts the address to a code with a secret that changes every day and is then deleted. After that, the code cannot be linked to a person or to another day. Events are stored for up to 5 years. They are anonymous, so they cannot be deleted individually. See the Aptabase [privacy policy](https://aptabase.com/legal/privacy).

The code is in [internal/stats](../internal/stats). A test fails if an event is missing from this page. A program built from the source code has no service key and sends nothing.

## Other connections

| Destination | When | Purpose |
| --- | --- | --- |
| Your other machines | While Jaywalk is running | Share the mouse, keyboard, clipboard and files |
| Local network | While Jaywalk is running | The server announces its name for discovery. To disable: **Settings > Connection > Network discovery** |
| DNS of your network | When a client searches for the server | Find a server registered in the DNS |
| GitHub | Every 12 hours, if updates are enabled. Never in the Microsoft Store package | Find and download new versions |
| `marceloroman.com.br` and GitHub | When you run the install command | Download the script and the program |

GitHub publishes the number of downloads of each file, without data about who downloaded it. Each install script downloads its own list of hashes, so this number shows how many times the script was used. The scripts send no other data. Microsoft provides the author with the number of installs and failures from the Store, under the [Microsoft privacy statement](https://privacy.microsoft.com/privacystatement).

## Data kept on the machine

The settings, the keys, the log and the list of the last 200 files sent and received stay on the machine. The list is in `files.json`, beside the settings. To clear it: **Files**, trash button. The files are not deleted.

## Questions

[Open an issue](https://github.com/marcelo-roman/jaywalk/issues).
