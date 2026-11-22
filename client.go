package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type client struct {
	conn     net.Conn
	nickname string
	room     *room
	commands chan<- command
}

func (c *client) readInput() {
	reader := bufio.NewReader(c.conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		args := strings.Split(msg, " ")
		for i := range args {
			args[i] = strings.TrimSuffix(args[i], "\n")
		}

		cmd := strings.TrimSpace(args[0])

		switch cmd {
		case "/rooms":
			c.commands <- command{
				id:     CMD_ROOMS,
				client: c,
				args:   args,
			}
		case "/members":
			c.commands <- command{
				id:     CMD_MEMBERS,
				client: c,
				args:   args,
			}
		case "/join":
			c.commands <- command{
				id:     CMD_JOIN,
				client: c,
				args:   args,
			}
		case "/nickname":
			c.commands <- command{
				id:     CMD_NICKNAME,
				client: c,
				args:   args,
			}
		case "/msg":
			c.commands <- command{
				id:     CMD_MSG,
				client: c,
				args:   args,
			}
		case "/leave":
			c.commands <- command{
				id:     CMD_LEAVE,
				client: c,
				args:   args,
			}
		case "/help":
			c.commands <- command{
				id:     CMD_HELP,
				client: c,
				args:   args,
			}
		case "/quit":
			c.commands <- command{
				id:     CMD_QUIT,
				client: c,
				args:   args,
			}
		default:
			c.sendErr(fmt.Errorf("unknown command: %s", cmd))
		}
	}
}

func (c *client) sendErr(err error) {
	c.conn.Write([]byte("ERROR: " + err.Error() + "\n"))
}

func (c *client) sendMsg(msg string) {
	c.conn.Write([]byte("> " + msg + "\n"))
}
