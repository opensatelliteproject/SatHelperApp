package Demuxer

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestTCPServerBroadcastMultipleClients(t *testing.T) {
	// Pick an ephemeral port by binding and closing a listener first,
	// or use a free port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	srv := NewTCPServer("127.0.0.1", port)
	srv.Start()
	defer srv.Stop()

	// Wait briefly for server to listen
	var c1, c2 net.Conn
	for i := 0; i < 20; i++ {
		c1, err = net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", itoa(port)), 100*time.Millisecond)
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial c1: %v", err)
	}
	defer c1.Close()

	c2, err = net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", itoa(port)), 100*time.Millisecond)
	if err != nil {
		t.Fatalf("dial c2: %v", err)
	}
	defer c2.Close()

	// Give server accept loop time to register both clients
	time.Sleep(50 * time.Millisecond)

	payload := []byte("hello-sathelper")
	srv.SendData(payload)

	for idx, c := range []net.Conn{c1, c2} {
		_ = c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		buf := make([]byte, len(payload))
		if _, err := io.ReadFull(c, buf); err != nil {
			t.Fatalf("client %d failed to read broadcast: %v", idx+1, err)
		}
		if string(buf) != string(payload) {
			t.Fatalf("client %d got %q, want %q", idx+1, buf, payload)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
