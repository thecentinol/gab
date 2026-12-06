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
	KindErr    Kind = "ERR"    // user or command error
	KindQuit   Kind = "QUIT"   // connection is ending
)

const fieldSep = "\t"

type Message struct {
	Kind Kind
	From string // KindMsg only
	Text string
}

func (m Message) Encode() string {
	if m.Kind == KindMsg {
		return string(m.Kind) + fieldSep + sanitize(m.From) + fieldSep + sanitize(m.Text)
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
	if msg.Kind == KindMsg {
		if from, text, ok := strings.Cut(rest, fieldSep); ok {
			msg.From, msg.Text = from, text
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
