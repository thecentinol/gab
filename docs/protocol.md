# Protocol

Server-to-client messages use the framed format defined in
`internal/protocol/protocol.go`. Every message is a single line:

```text
KIND\t[from\t]text\n
```

| Kind     | Fields             | Meaning                                  |
| -------- | ------------------ | ---------------------------------------- |
| `NOTICE` | `text`             | System information for one client        |
| `MSG`    | `from`, `text`     | Room chat message                        |
| `DM`     | `from`, `text`     | Direct message                           |
| `STATE`  | `nickname`, `room` | The receiving client's nickname and room |
| `ERR`    | `text`             | User or command error                    |
| `QUIT`   | `text`             | The connection is ending                 |

Example lines (tabs shown as `\t`):

```text
MSG\talice\thello, world!
DM\tbob\tpsst, hey
STATE\talice\tgeneral
NOTICE\twelcome to general
```

Tabs and newlines in user-supplied fields are replaced with spaces, and other
control characters are stripped, so fields cannot break the framing. Client
input is parsed with the same rules (`protocol.ParseInput`): surrounding
whitespace is trimmed, the command is split from the rest on the first space,
and the remainder is split on spaces (tabs are not separators).
