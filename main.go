package main

import (
	"log"
	"net"
)

func main() {
	s := newServer()
	go s.run()

	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := listener.Close(); err != nil {
			log.Printf("failed to close connection: %s", err.Error())
		}
	}()

	log.Println("Server started on :8000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go s.newClient(conn)
	}
}
