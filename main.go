package main

import (
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	s := newServer()
	go s.run()

	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Server started on :8000")

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigs
		log.Printf("%s signal received, shutting down...", sig.String())
		s.shutdown()
		if err := listener.Close(); err != nil {
			log.Printf("failed to close connection: %s", err.Error())
		}
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			log.Printf("accept error: %s", err.Error())
			continue
		}

		go s.newClient(conn)
	}
}
