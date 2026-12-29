package main

import (
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"text/tabwriter"

	"github.com/thecentinol/gab/internal/protocol"
)

type server struct {
	mu       sync.Mutex
	clients  map[*client]struct{}
	rooms    map[string]*room
	commands chan command
}

func newServer() *server {
	return &server{
		mu:       sync.Mutex{},
		clients:  make(map[*client]struct{}),
		rooms:    make(map[string]*room),
		commands: make(chan command),
	}
}

func (s *server) run() {
	for cmd := range s.commands {
		switch cmd.id {
		case CMD_ROOMS:
			s.getRooms(cmd.client)
		case CMD_MEMBERS:
			s.getRoomMembers(cmd.client, cmd.client.room)
		case CMD_JOIN:
			s.joinRoom(cmd.client, cmd.args)
		case CMD_NICKNAME:
			s.setNickname(cmd.client, cmd.args)
		case CMD_MSG:
			s.sendMsg(cmd.client, cmd.args)
		case CMD_DM:
			s.sendDM(cmd.client, cmd.args)
		case CMD_LEAVE:
			s.leaveRoom(cmd.client, cmd.client.room)
		case CMD_HELP:
			s.printHelp(cmd.client)
		case CMD_QUIT:
			s.quit(cmd.client)
		}
	}
}

func (s *server) newClient(conn net.Conn) {
	log.Printf("new client has connected: %s", conn.RemoteAddr().String())

	c := &client{
		conn:     conn,
		nickname: "anonymous",
		commands: s.commands,
	}

	s.mu.Lock()
	s.clients[c] = struct{}{}
	s.mu.Unlock()

	c.sendState()
	c.readInput()
}

func (s *server) getRooms(c *client) {
	if len(s.rooms) == 0 {
		c.notify("no rooms available, create one: /join <room_name>")
		return
	}

	var rooms []string

	for name := range s.rooms {
		rooms = append(rooms, name)
	}

	c.notify(fmt.Sprintf("available rooms: %s", strings.Join(rooms, ", ")))
}

func (s *server) getRoomMembers(c *client, room *room) {
	if room == nil {
		c.notify("no members in this room")
		return
	} else if len(room.members) == 1 {
		c.notify("its just you in here, all alone and no one to see")
		return
	}

	members := make([]string, 0, len(room.members))
	for addr, member := range room.members {
		if member.conn != c.conn {
			members = append(members, strings.Join([]string{addr.String(), member.nickname}, " "))
		}
	}
	c.notify("members:\n" + strings.Join(members, "\n"))
}

func (s *server) joinRoom(c *client, args []string) {
	if len(args) < 2 {
		c.sendErr(fmt.Errorf("usage: /join <room_name>"))
		return
	}
	roomName := strings.ToLower(args[1])

	if c.room != nil {
		if c.room.name == roomName {
			c.notify(fmt.Sprintf("you're already in %s", roomName))
			return
		}
		s.leaveRoom(c, c.room)
	}

	r, ok := s.rooms[roomName]
	if !ok {
		// NOTE: move this to a separate createRoom() method if more logic is added
		r = &room{
			name:    roomName,
			members: make(map[net.Addr]*client),
		}

		s.rooms[roomName] = r
	}

	r.members[c.conn.RemoteAddr()] = c

	// set the clients room to the current one
	c.room = r

	// notify members that there's a new member
	r.broadcastInfo(c, fmt.Sprintf("%s has joined the room", c.nickname))
	// welcome new member
	c.notify(fmt.Sprintf("welcome to %s", r.name))
	c.sendState()
}

func (s *server) setNickname(c *client, args []string) {
	if len(args) < 2 {
		c.sendErr(fmt.Errorf("please specify a nickname"))
		return
	}

	c.nickname = args[1]
	c.notify(fmt.Sprintf("nickname set to: %s", c.nickname))
	c.sendState()
}

func (s *server) sendMsg(c *client, args []string) {
	if c.room == nil {
		c.notify("join a room to send messages: /join <room_name>")
		return
	}

	c.room.broadcastMsg(c, c.nickname, strings.Join(args[1:], " "))
}

func (s *server) sendDM(c *client, args []string) {
	if c.room == nil {
		c.notify("join a room to send DM's: /join <room_name>")
		return
	}

	if len(args) < 3 {
		c.notify("incorrect usage: /dm <nickname/address> <message>")
		return
	}

	c.room.sendDM(c, c.nickname, args[1], strings.Join(args[2:], " "))
}

// leaveRoom removes the user from their current room
func (s *server) leaveRoom(c *client, room *room) {
	if room == nil {
		return
	}

	delete(room.members, c.conn.RemoteAddr())
	c.room = nil
	c.sendState()

	if len(room.members) == 0 {
		delete(s.rooms, room.name)
		return
	}

	// notify other members that the current member has left the room
	room.broadcastInfo(c, fmt.Sprintf("%s has left the room", c.nickname))
}

func (s *server) printHelp(c *client) {
	var builder strings.Builder
	tw := tabwriter.NewWriter(&builder, 0, 0, 2, ' ', 0)

	fmt.Fprintf(tw, "%s\n", "available commands:")
	fmt.Fprintf(tw, "%s\t%s\n", "/rooms", "show available rooms")
	fmt.Fprintf(tw, "%s\t%s\n", "/members", "show all members in your room, exclusing you")
	fmt.Fprintf(tw, "%s\t%s\n", "/join <room_name>", "join a room, or create one if it doesnt exist")
	fmt.Fprintf(tw, "%s\t%s\n", "/nickname <nickname>", "set your nickname")
	fmt.Fprintf(tw, "%s\t%s\n", "/msg <message>", "send a msg")
	fmt.Fprintf(tw, "%s\t%s\n", "/dm <nickname/address> <message>", "send a direct message")
	fmt.Fprintf(tw, "%s\t%s\n", "/leave", "leave the room")
	fmt.Fprintf(tw, "%s\t%s\n", "/help", "print this text")
	fmt.Fprintf(tw, "%s\t%s\n", "/quit", "take a guess what this is for")

	if err := tw.Flush(); err != nil {
		c.sendErr(fmt.Errorf("failed to print help: %s", err.Error()))
	}

	c.notify(strings.TrimSuffix(builder.String(), "\n"))
}

func (s *server) quit(c *client) {
	s.mu.Lock()
	_, ok := s.clients[c]
	delete(s.clients, c)
	s.mu.Unlock()

	if !ok {
		return // already quit
	}

	log.Printf("client has disconnected: %s", c.conn.RemoteAddr().String())

	if c.room != nil {
		s.leaveRoom(c, c.room)
	}

	c.writeFrame(protocol.Message{Kind: protocol.KindQuit, Text: "connection closed"})

	if err := c.conn.Close(); err != nil {
		c.sendErr(fmt.Errorf("failed to close connection: %s", err.Error()))
	}
}

func (s *server) shutdown() {
	s.mu.Lock()
	for c := range s.clients {
		c.notify("server shutting down...")
		s.quit(c)
	}
	s.mu.Unlock()
}
