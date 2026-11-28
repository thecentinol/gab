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

const maxArgsLen = 1024

var errLineTooLong = errors.New("line too long")

func (c *client) readInput() {
	reader := bufio.NewReader(c.conn)

	defer func() {
		c.commands <- command{id: CMD_QUIT, client: c}
	}()

	for {
		cmd, args, err := readLineLimited(reader)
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
			c.sendErr(fmt.Errorf("unknown command: %s", cmd))
		}
	}
}

// readLineLimited returns [errLineTooLong] if args length exceeds [maxArgsLen].
// Otherwise the cmd and args are returned
func readLineLimited(r *bufio.Reader) (cmd string, args []string, err error) {
	var buf strings.Builder
	tooLong := false

	for {
		input, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return "", nil, err
		}

		args := strings.Split(input, " ")
		args[len(args)-1] = strings.TrimSuffix(string(args[len(args)-1]), "\n")

		if !tooLong {
			if len(args) > 1 && buf.Len()+len(args[1]) > maxArgsLen {
				tooLong = true
				buf.Reset()
			} else {
				buf.Write([]byte(input)) //nolint:revive
			}
		}

		if err == nil {
			if tooLong {
				return "", nil, errLineTooLong
			}

			cmd := strings.TrimSpace(args[0])

			return cmd, args, nil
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
