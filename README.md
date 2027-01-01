# gab

A lightweight TCP chat server with a terminal UI (TUI) client, written in Go.

## demo
https://github.com/user-attachments/assets/67a542e6-44cf-40eb-b02e-8374a9b32c77

`gab` consists of two binaries:

- **Server** — a TCP chat server. Clients connect, pick a nickname (optional),
  join ephemeral rooms, broadcast messages to a room, and send DMs to individual members.
- **UI client** — a full-screen TUI built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), and [Lip Gloss](https://github.com/charmbracelet/lipgloss) that
  connects to the server.

There's no account system, authentication, TLS, or persistence: all state lives
in memory and disappears when the server stops. I built Gab to learn more about
TCP and Go networking.

## Requirements

- Go 1.27.4 or newer (see `go.mod`)
- `make` (optional, for the convenience targets below)

## Quick start

Build both binaries into `bin/`:

```sh
make build          # => bin/server and bin/ui
```

Then start the server in one terminal and the UI in another:

```sh
make serve          # or ./bin/server (Listens on :8000)
make run-ui         # or ./bin/ui (Connects to :8000)
```

Talk to yourself (and anyone else who joins):

```
/nickname alice
/join general
/msg hello, world!
```

## Commands

Commands are sent as plain lines over the TCP connection. In the UI, type them
into the input box and press `Enter`.

| Command                            | Description                                                           |
| ---------------------------------- | --------------------------------------------------------------------- |
| `/help`                            | Print the list of available commands                                  |
| `/nickname <nickname>`             | Set your nickname (shown to others; defaults to `anonymous`)          |
| `/join <room_name>`                | Join a room, creating it if it does not exist (names are lower-cased) |
| `/rooms`                           | List available rooms                                                  |
| `/members`                         | List other members of your current room (address and nickname)        |
| `/msg <message>`                   | Send a message to everyone else in your current room                  |
| `/dm <nickname/address> <message>` | Send a DM to a member of your room                                    |
| `/leave`                           | Leave your current room                                               |
| `/quit`                            | Take a guess what this is for                                         |

Notes:

- You must join a room before using `/msg`, `/dm`, or `/members`.
- Joining a different room automatically leaves the current one.
- Nicknames are not required to be unique. If several members share a nickname,
  DM-ing by that nickname is rejected and the server asks you to use the
  member's address instead (as shown by `/members`, e.g. `127.0.0.1:54321`).
- Input lines are limited to 1024 characters for the command and its arguments;
  longer lines are rejected with an error.
- Anything that is not a known `/command` is rejected as an unknown command.

## TUI keybinds

| Key       | Action                                                  |
| --------- | ------------------------------------------------------- |
| `Enter`   | Send the current input                                  |
| `Tab`     | Switch focus between the input box and the chat history |
| `↑` / `↓` | Navigate input history (while the input is focused)     |
| `k` / `↑` | Scroll chat history up (while the chat is focused)      |
| `j` / `↓` | Scroll chat history down (while the chat is focused)    |
| `Ctrl+S`  | Toggle input suggestions                                |
| `Ctrl+C`  | Quit the UI                                             |

The footer shows your current room (once joined) and nickname, along with the
keybind hints. Your own `/msg` and `/dm` messages are echoed locally by the UI,
since the server only delivers them to the other members.

## Connecting with a raw TCP client

The server speaks plain text on the wire, so any TCP client works — for example:

```sh
# using netcat
nc localhost 8000
```

```text
/nickname alice
/join general
/msg hello
/quit
```

> NOTE: support for TCP clients like netcat might drop when encryption is added!

Server responses are single-line, tab-separated frames (see
[docs/protocol.md](docs/protocol.md)), so raw output looks like `NOTICE<TAB>welcome to general`.

## Protocol

Server replies are single-line, tab-separated frames —
`KIND\t[from\t]text\n`, e.g. `MSG\talice\thello`. The full kind table,
examples, and the framing/sanitization rules live in
[docs/protocol.md](docs/protocol.md).

## Development

### Makefile targets

```sh
make build         # server + UI binaries -> bin/
make serve         # build and run the server
make run-ui        # build and run the UI
make test-unit     # go test ./... -count=1 -short
make test-load     # 10,000-client load/leak test, with -race
make lint          # golangci-lint
make fmt-check     # gofumpt -extra, check only
make fmt-write     # gofumpt -extra -w
make clean         # go clean, remove bin/
make help          # list all targets
```

The load test (`load_test.go`) simulates 10,000 clients at a concurrency of
100 — connecting, joining rooms, messaging, and disconnecting abruptly or
cleanly — and asserts that no goroutines, clients, or empty rooms leak.

## Limitations

- Rooms and messages exist only in memory for the lifetime of the process.
  Encryption is planned.
