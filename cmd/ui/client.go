package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"
)

type serverMsgKind int

const (
	SERVER_MSG_NOTIFICATION serverMsgKind = iota
	SERVER_MSG_BROADCAST
	SERVER_MSG_ERR
	SERVER_MSG_DISCONNECT
)

type serverMsg struct {
	kind serverMsgKind
	text string
}

type client struct {
	conn net.Conn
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
	switch {
	case strings.HasPrefix(line, "ERROR: "):
		return serverMsg{kind: SERVER_MSG_ERR, text: line}
	case strings.HasPrefix(line, "  "):
		return serverMsg{kind: SERVER_MSG_NOTIFICATION, text: line}
	default:
		return serverMsg{kind: SERVER_MSG_BROADCAST, text: line}
	}
}

func (c *client) sendMsg(msg string) error {
	_, err := c.conn.Write([]byte(msg + "\n"))
	if err != nil && !errors.Is(err, syscall.EPIPE) {
		return fmt.Errorf("failed to send message: %s", err.Error())
	}
	return nil
}
