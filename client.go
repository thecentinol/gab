package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"syscall"

	"github.com/thecentinol/gab/internal/protocol"
)

type client struct {
	conn     net.Conn
	nickname string
	room     *room
	commands chan<- command
}

const maxArgsLen = 1024

var errLineTooLong = errors.New("line too long")

func (c *client) readInput() {
	reader := bufio.NewReader(c.conn)

	defer func() {
		c.commands <- command{id: CMD_QUIT, client: c}
	}()

	for {
		cmd, args, err := readInputLimited(reader)
		if err != nil {
			if errors.Is(err, errLineTooLong) {
				c.sendErr(errLineTooLong)
				continue
			}
			return
		}

		switch cmd {
		case "/rooms":
			c.commands <- command{id: CMD_ROOMS, client: c, args: args}

		case "/members":
			c.commands <- command{id: CMD_MEMBERS, client: c, args: args}

		case "/join":
			c.commands <- command{id: CMD_JOIN, client: c, args: args}

		case "/nickname":
			c.commands <- command{id: CMD_NICKNAME, client: c, args: args}

		case "/msg":
			c.commands <- command{id: CMD_MSG, client: c, args: args}

		case "/dm":
			c.commands <- command{id: CMD_DM, client: c, args: args}

		case "/leave":
			c.commands <- command{id: CMD_LEAVE, client: c, args: args}

		case "/help":
			c.commands <- command{id: CMD_HELP, client: c, args: args}

		case "/quit":
			c.commands <- command{id: CMD_QUIT, client: c, args: args}

		default:
			if cmd != "" {
				c.sendErr(fmt.Errorf("unknown command: %s", cmd))
			}
		}
	}
}

// readInputLimited returns [errLineTooLong] if args length exceeds [maxArgsLen].
// Otherwise the cmd and args are returned
func readInputLimited(r *bufio.Reader) (string, []string, error) {
	var buf strings.Builder
	tooLong := false

	for {
		input, err := r.ReadSlice('\n')
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return "", nil, err
		}

		if !tooLong {
			buf.Write(input) //nolint:revive

			s := strings.TrimSuffix(buf.String(), "\n")
			cmd, rest, _ := strings.Cut(s, " ")

			if len(cmd) > maxArgsLen || len(rest) > maxArgsLen {
				tooLong = true
				buf.Reset()
			}
		}

		if errors.Is(err, bufio.ErrBufferFull) {
			continue // no newline yet, keep reading (discarding if tooLong)
		}

		if tooLong {
			return "", nil, errLineTooLong
		}

		cmd, args, ok := protocol.ParseInput(buf.String())
		if !ok {
			return "", nil, nil // empty input is fine
		}
		return cmd, args, nil
	}
}

func (c *client) writeFrame(m protocol.Message) {
	if _, err := c.conn.Write([]byte(m.Encode() + "\n")); err != nil && !errors.Is(err, syscall.EPIPE) {
		log.Printf(
			"connection %s failed to send %s: %s",
			c.conn.RemoteAddr().String(), m.Kind, err.Error(),
		)
	}
}

func (c *client) notify(text string) {
	for _, line := range strings.Split(text, "\n") {
		c.writeFrame(protocol.Message{Kind: protocol.KindNotice, Text: line})
	}
}

func (c *client) sendMsg(from, text string) {
	c.writeFrame(protocol.Message{Kind: protocol.KindMsg, From: from, Text: text})
}

func (c *client) sendDM(from, text string) {
	c.writeFrame(protocol.Message{Kind: protocol.KindDM, From: from, Text: text})
}

func (c *client) sendState() {
	room := ""
	if c.room != nil {
		room = c.room.name
	}
	c.writeFrame(protocol.Message{Kind: protocol.KindState, Nick: c.nickname, Room: room})
}

func (c *client) sendErr(err error) {
	c.writeFrame(protocol.Message{Kind: protocol.KindErr, Text: err.Error()})
}
