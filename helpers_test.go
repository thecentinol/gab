package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"
)

func startTestServer(t *testing.T) (*server, string) {
	t.Helper()

	s := newServer()
	go s.run()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(
		func() {
			if err := ln.Close(); err != nil {
				t.Errorf("failed to close listener: %v", err)
			}
		},
	)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.newClient(conn)
		}
	}()

	return s, ln.Addr().String()
}

// runClient connects and behaves in one of four ways, depending on i
func runClient(addr string, i int) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	send := func(format string, a ...any) { fmt.Fprintf(conn, format+"\n", a...) }
	room := fmt.Sprintf("room-%d", i%5)

	switch i % 4 {
	case 0: // clean: /quit, and the server must close the connection
		send("/nickname user-%d", i)
		send("/join %s", room)
		send("/msg hello")
		send("/quit")

		if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
			return fmt.Errorf("failed to SetReadDeadline in runClient: %w", err)
		}

		if _, err := io.Copy(io.Discard, conn); err != nil {
			return fmt.Errorf("server did not close the connection after /quit: %w", err)
		}
	case 1: // abrupt: vanish while in a room, no /quit
		send("/nickname user-%d", i)
		send("/join %s", room)
		send("/msg hello")
	case 2: // never joins a room
		send("/nickname user-%d", i)
	case 3: // joins, leaves, then vanishes
		send("/join %s", room)
		send("/leave")
	}
	return nil
}

func waitForGoroutines(t *testing.T, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for runtime.NumGoroutine() > want {
		if time.Now().After(deadline) {
			if err := pprof.Lookup("goroutine").WriteTo(os.Stderr, 1); err != nil {
				t.Errorf("failed to get goroutine profile: %v", err)
			} // identical stacks grouped with counts
			t.Fatalf("goroutine leak: have %d, want <= %d", runtime.NumGoroutine(), want)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func heapAlloc() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}
