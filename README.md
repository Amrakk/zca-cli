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

Later runs reuse the Zalo session cookies stored in the local database. If they are missing or no longer valid, the app opens a sign-in screen with a terminal-rendered QR code and the fallback image path `~/.zca-cli/login-qr.png`. The image is removed after login.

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
| `?` | Show shortcuts for the active pane and global actions |
| `Enter` | Open a conversation, focus the composer, or send |
| `Esc` | Return to the previous pane while keeping the draft |
| `Ctrl+C` | Exit |

Terminals 80 columns or wider show chats and conversation together. Narrower terminals show one focused pane at a time.

## Local data

The application stores credentials, contacts, groups, conversations, and messages in `~/.zca-cli/zca.db`. The directory and database are restricted to the current OS user, but their contents are not separately encrypted; protect your OS account and backups.

Runtime logs are appended to `~/.zca-cli/zca.log` with user-only permissions so background activity does not corrupt the TUI.

Optional TUI configuration lives at `~/.config/zca-cli/config.json` on Linux (or the OS configuration directory elsewhere). For example:

```json
{
  "sidebar_width": 34,
  "wide_layout_width": 90,
  "keys": {
    "quit": ["ctrl+q"],
    "next_pane": ["tab", "ctrl+n"],
    "previous_pane": ["shift+tab", "ctrl+p"]
  }
}
```

All fields are optional. Configurable key actions are `up`, `down`, `page_up`, `page_down`, `first`, `last`, `open`, `compose`, `send`, `back`, `search`, `apply`, `retry`, `help`, `next_pane`, `previous_pane`, and `quit`. `Ctrl+C` always remains available as an unconditional quit key; configured `quit` keys are added alongside it. The help panel always reflects configured keys.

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
