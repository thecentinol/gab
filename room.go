package main

import (
	"fmt"
	"net"
)

type room struct {
	name    string
	members map[net.Addr]*client
}

func (r *room) broadcastInfo(sender *client, msg string) {
	for addr, m := range r.members {
		if addr != sender.conn.RemoteAddr() {
			m.notify(msg)
		}
	}
}

func (r *room) broadcastMsg(sender *client, from, text string) {
	for addr, m := range r.members {
		if addr != sender.conn.RemoteAddr() {
			m.sendMsg(from, text)
		}
	}
}

func (r *room) sendDM(sender *client, from, to, text string) {
	for addr, m := range r.members {
		if addr.String() == to || m.nickname == to {
			m.sendDM(from, text)
			return
		}
	}

	sender.notify(fmt.Sprintf("couldn't find %s", to))
}
