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
	duplicateCnt := 0
	var receiver *client

	for addr, m := range r.members {
		if m.nickname == to {
			duplicateCnt++
			if receiver == nil {
				receiver = m
			}
		} else if addr.String() == to && receiver == nil {
			duplicateCnt++
			receiver = m
		}
	}

	if duplicateCnt == 0 {
		sender.notify(fmt.Sprintf("couldn't find %s", to))
		return
	} else if duplicateCnt > 1 {
		sender.sendErr(fmt.Errorf("found multiple %s's, please use address", to))
		return
	}

	if receiver != nil {
		receiver.sendDM(from, text)
		return
	}
}
