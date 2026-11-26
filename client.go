package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"syscall"
)

type client struct {
	conn     net.Conn
	nickname string
	room     *room
	commands chan<- command
}

const maxLineLen = 1024

var errLineTooLong = errors.New("line too long")

func (c *client) readInput() {
	reader := bufio.NewReader(c.conn)

	defer func() {
		c.commands <- command{id: CMD_QUIT, client: c}
	}()

	for {
		msg, err := readLineLimited(reader)
		if err != nil {
			if errors.Is(err, errLineTooLong) {
				c.sendErr(errLineTooLong)
				continue
			}
			return
		}

		args := strings.Split(msg, " ")
		for i := range args {
			args[i] = strings.TrimSuffix(args[i], "\n")
		}

		cmd := strings.TrimSpace(args[0])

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
			c.sendErr(fmt.Errorf("unknown command: %s", cmd))
		}
	}
}

// readLineLimited checks if a line's length exceeds [maxLineLen]
// and returns an [errLineTooLong] error if that's the case
func readLineLimited(r *bufio.Reader) (string, error) {
	var buf strings.Builder
	tooLong := false

	for {
		frag, err := r.ReadSlice('\n')
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return "", err
		}

		if !tooLong {
			if buf.Len()+len(frag) > maxLineLen {
				tooLong = true
				buf.Reset()
			} else {
				buf.Write(frag) //nolint:revive
			}
		}

		if err == nil {
			if tooLong {
				return "", errLineTooLong
			}

			return buf.String(), nil
		}
	}
}

func (c *client) sendErr(err error) {
	_, errW := c.conn.Write([]byte("ERROR: " + err.Error() + "\n"))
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
