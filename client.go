package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"syscall"

	"github.com/fatih/color"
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

		line := strings.TrimSpace(buf.String())
		cmd, rest, _ := strings.Cut(line, " ")

		args := []string{cmd}

		if rest != "" {
			args = append(args, strings.Split(rest, " ")...)
		}

		return cmd, args, nil
	}
}

func (c *client) notify(text string) {
	_, err := c.conn.Write([]byte("  " + text + "\n"))
	if err != nil && !errors.Is(err, syscall.EPIPE) {
		log.Printf(
			"failed to send notification to connection %s: %s",
			c.conn.RemoteAddr().String(), err.Error(),
		)
	}
}

func (c *client) sendErr(err error) {
	_, errW := c.conn.Write([]byte(color.New(color.FgRed).Sprint(" ERROR: ") + err.Error() + "\n"))
	if errW != nil {
		log.Printf(
			"connection %s failed to send error: %s", c.conn.RemoteAddr().String(),
			errW.Error(),
		)
	}
}

func (c *client) sendMsg(msg string) {
	_, err := c.conn.Write([]byte("> " + msg + "\n"))
	if err != nil &&
		!errors.Is(err, syscall.EPIPE) {
		log.Printf(
			"connection %s failed to send message: %s", c.conn.RemoteAddr().String(),
			err.Error(),
		)
	}
}
