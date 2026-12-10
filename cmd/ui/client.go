package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"github.com/thecentinol/gab/internal/protocol"
)

type serverMsgKind int

const (
	SERVER_MSG_NOTIFICATION serverMsgKind = iota
	SERVER_MSG_BROADCAST
	SERVER_MSG_DM
	SERVER_MSG_STATE
	SERVER_MSG_ERR
	SERVER_MSG_DISCONNECT
)

type serverMsg struct {
	kind serverMsgKind
	nick string
	room string
	text string
}

type client struct {
	conn     net.Conn
	nickname string
	room     string
}

func connect(addr string) (*client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}

	return &client{conn: conn}, nil
}

func (c *client) Close() error {
	if err := c.conn.Close(); err != nil {
		return err
	}
	return nil
}

func (c *client) listen(p *tea.Program) {
	sc := bufio.NewScanner(c.conn)
	for sc.Scan() {
		p.Send(parseLine(sc.Text()))
	}

	err := sc.Err()
	if err == nil {
		err = errors.New("disconnected")
	}
	p.Send(serverMsg{kind: SERVER_MSG_DISCONNECT, text: err.Error()})
}

func parseLine(line string) serverMsg {
	msg := protocol.Decode(line)

	switch msg.Kind {
	case protocol.KindState:
		return serverMsg{kind: SERVER_MSG_STATE, nick: msg.Nick, room: msg.Room}
	case protocol.KindErr:
		return serverMsg{kind: SERVER_MSG_ERR, text: msg.Text}
	case protocol.KindNotice:
		return serverMsg{kind: SERVER_MSG_NOTIFICATION, text: msg.Text}
	case protocol.KindQuit:
		return serverMsg{kind: SERVER_MSG_DISCONNECT, text: msg.Text}
	case protocol.KindMsg:
		return serverMsg{kind: SERVER_MSG_BROADCAST, text: msg.From + ": " + msg.Text}
	case protocol.KindDM:
		return serverMsg{kind: SERVER_MSG_DM, text: msg.From + " [dm]: " + msg.Text}
	default:
		return serverMsg{kind: SERVER_MSG_BROADCAST, text: msg.Text}
	}
}

func (c *client) sendMsg(msg string) error {
	_, err := c.conn.Write([]byte(msg + "\n"))
	if err != nil && !errors.Is(err, syscall.EPIPE) {
		return fmt.Errorf("failed to send message: %s", err.Error())
	}
	return nil
}
