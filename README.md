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
| `r` | Retry a failed read, or manually refresh contacts |
| `?` | Show shortcuts for the active pane and global actions |
| `Enter` | Open a conversation, focus the composer, or send |
| `Esc` | Return to the previous pane while keeping the draft |
| `Ctrl+C` | Exit |

Terminals 80 columns or wider show chats and conversation together. Narrower terminals show either the chat list or the conversation with its composer.

Listener status remains visible in the footer: green `●` connected, amber `◐` connecting, red `●` disconnected, and muted `○` offline. Terminals without color use `+`, `~`, `!`, and `-` respectively.

## Interface preview

Wide workspace:

```text
┌ Chats ────────────────────┐┌ Alice · Direct ─────────────────────────┐
│ / Search chats            ││                  Today                  │
│ › Alice               2m  ││ Alice · 09:40                           │
│   Design Team        18m  ││  Are we still meeting today?           │
│                           ││                         You · 09:41      │
│                           ││              Yes, the usual place works.│
│                           │├─────────────────────────────────────────┤
│                           ││ Message to Alice                     ⠋  │
│                           ││ > Write a message…                      │
└───────────────────────────┘└─────────────────────────────────────────┘
● Connected · ↑/k up · ↓/j down · ? help                 zca v0.0.1
```

Wide sign-in:

```text
  zca                         █▀▀█ █▀█ █▀▀█       Sign in with Zalo
  Zalo in your terminal       █▄▄█ ▀▄▀ █▄▄█       1. Open Zalo
                              ▀  ▀ █ █ ▀  ▀       2. Open the QR scanner
  Secure QR sign-in                                3. Scan and confirm
  No password is stored here.                      Waiting for confirmation…
```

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
