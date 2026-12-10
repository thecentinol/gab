// Package protocol defines the framed line format used between the server and
// its clients. Every message is a single line:
//
//	KIND\t[from\t]text\n
//
// The kind tells the client what the line is; how it is displayed is up to the
// client
package protocol

import "strings"

type Kind string

const (
	KindNotice Kind = "NOTICE" // system information for one client
	KindMsg    Kind = "MSG"    // chat message, includes the sender
	KindDM     Kind = "DM"     // chat message, includes the sender
	KindState  Kind = "STATE"  // the nickname and room for one client
	KindErr    Kind = "ERR"    // user or command error
	KindQuit   Kind = "QUIT"   // connection is ending
)

const fieldSep = "\t"

type Message struct {
	Kind Kind
	From string // KindMsg | KindDM only
	To   string // KindDM only
	Nick string // KindState only
	Room string // KindState only
	Text string
}

func (m Message) Encode() string {
	switch m.Kind {
	case KindMsg:
		return string(KindMsg) + fieldSep + sanitize(m.From) + fieldSep + sanitize(m.Text)
	case KindDM:
		return string(KindDM) + fieldSep + sanitize(m.From) + fieldSep + sanitize(m.Text)
	case KindState:
		return string(KindState) + fieldSep + sanitize(m.Nick) + fieldSep + sanitize(m.Room)
	}

	return string(m.Kind) + fieldSep + sanitize(m.Text)
}

// Decode parses a single line. A line without a kind separator is returned
// with an empty kind and its text intact, so callers can fall back to plain
// output
func Decode(line string) Message {
	line = strings.TrimSuffix(line, "\r")

	kind, rest, ok := strings.Cut(line, fieldSep)
	if !ok {
		return Message{Text: line}
	}

	msg := Message{Kind: Kind(kind), Text: rest}

	switch msg.Kind {
	case KindMsg:
		if from, text, ok := strings.Cut(rest, fieldSep); ok {
			msg.From, msg.Text = from, text
		}
	case KindDM:
		if from, text, ok := strings.Cut(rest, fieldSep); ok {
			msg.From, msg.Text = from, text
		}
	case KindState:
		if nick, room, ok := strings.Cut(rest, fieldSep); ok {
			msg.Nick, msg.Room = nick, room
		}
	}

	return msg
}

// sanitize strips characters that would break framing or inject terminal
// control sequences
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return ' '
		case r < 0x20 || r == 0x7f:
			return -1
		default:
			return r
		}
	}, s)
}

// ParseInput applies the same rules the server uses: trim surrounding
// whitespace, split the command from the first ASCII space, then split the
// remainder on single spaces. It reports false for blank input.
//
// Tabs are not separators, matching the server.
func ParseInput(input string) (string, []string, bool) {
	line := strings.TrimSpace(input)
	if line == "" {
		return "", nil, false
	}
	cmd, rest, _ := strings.Cut(line, " ")

	args := []string{cmd}

	if rest != "" {
		args = append(args, strings.Split(rest, " ")...)
	}

	return cmd, args, true
}
