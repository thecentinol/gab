package main

import (
	"fmt"
	"net"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	const total, concurrency = 10_000, 100

	srv, addr := startTestServer(t)
	time.Sleep(100 * time.Millisecond)
	baseline := runtime.NumGoroutine()
	heapBefore := heapAlloc()

	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i := range total {
		sem <- struct{}{}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := runClient(addr, i); err != nil {
				t.Errorf("client %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()

	// 1. Every per-client goroutine on the server should be gone.
	waitForGoroutines(t, baseline, 5*time.Second)

	// 2. Empty rooms should have been deleted. Ask the server from a fresh client.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close() // covers early failures, a second Close() is fine

	fmt.Fprint(conn, "/rooms\n")
	if err := conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond)); err != nil {
		t.Errorf("failed to SetReadDeadline in TestLoad: %v", err)
	}

	var got strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		got.Write(buf[:n]) //nolint:revive // Write always returns a nil error
		if err != nil {
			break
		}
	}
	if strings.Contains(got.String(), "room-") {
		t.Errorf("rooms leaked after all clients left: %q", got.String())
	}

	if err := conn.Close(); err != nil {
		t.Errorf("failed to close connection: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		srv.mu.Lock()
		n := len(srv.clients)
		srv.mu.Unlock()

		if n == 0 {
			break
		}

		if time.Now().After(deadline) {
			t.Errorf("clients leaked after all clients disconnected: %v", n)
		}

		time.Sleep(20 * time.Millisecond)
	}

	// 3. Heap: logged, not asserted, since it's noisy.
	t.Logf("goroutines: baseline=%d now=%d", baseline, runtime.NumGoroutine())
	t.Logf("heap: before=%d KB after=%d KB", heapBefore/1024, heapAlloc()/1024)
}
