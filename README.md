# zca-cli

An unofficial Zalo terminal client built with Go, [zcago](https://github.com/amrakk/zcago), Bubble Tea, and SQLite.

## MVP features

- QR login on first run and saved-session login afterward
- Friend and group synchronization
- Historical and live message persistence
- Persisted conversation and message views
- Text messages to existing user and group conversations
- Cached chat access when contact sync or the live listener is temporarily unavailable

## Run

Requires Go 1.25 or newer.

```sh
make run
```

On first run, scan the QR image written to `~/.zca-cli/login-qr.png`. It is removed after login. Later runs reuse the Zalo session cookies stored in the local database.

Build a standalone binary with:

```sh
make build
./zca-cli
```

## Controls

| Key | Action |
| --- | --- |
| `Tab` / `Shift+Tab` | Move between chats, messages, and composer |
| `↑` / `k`, `↓` / `j` | Select a chat or scroll messages in the focused pane |
| `PgUp` / `PgDn`, `g` / `G` | Page or jump to the start/end of the focused list |
| `/` | Search chat names and message previews |
| `r` | Retry a failed chat or message refresh |
| `Enter` | Open a conversation, focus the composer, or send |
| `Esc` | Return to the previous pane while keeping the draft |
| `Ctrl+C` | Exit |

Terminals 80 columns or wider show chats and conversation together. Narrower terminals show one focused pane at a time.

## Local data

The application stores credentials, contacts, groups, conversations, and messages in `~/.zca-cli/zca.db`. The directory and database are restricted to the current OS user, but their contents are not separately encrypted; protect your OS account and backups.

Runtime logs are appended to `~/.zca-cli/zca.log` with user-only permissions so background activity does not corrupt the TUI.

User configuration will live in the OS configuration directory (`~/.config/zca-cli` on Linux). The directory is reserved now; shortcut and TUI customization will be added later.

## MVP limitations

- Existing conversations only; there is no contact picker for starting a new chat.
- Text messages only; attachments, replies, reactions, receipts, and message-history search are not implemented.
- This project uses an unofficial Zalo API and may require updates when Zalo changes its web protocol.

## Verify

```sh
go test ./...
go test -race ./internal/app ./internal/tui
go vet ./...
```
