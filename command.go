package main

type cmdID int

const (
	CMD_ROOMS = iota
	CMD_MEMBERS
	CMD_JOIN
	CMD_NICKNAME
	CMD_MSG
	CMD_DM
	CMD_LEAVE
	CMD_HELP
	CMD_QUIT
)

type command struct {
	id     cmdID
	client *client
	args   []string
}
