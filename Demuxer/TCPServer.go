package Demuxer

import (
	"fmt"
	"net"
	"sync"

	SLog "github.com/opensatelliteproject/SatHelperApp/Logger"
)

const tcpClientQueueSize = 256

type tcpClient struct {
	conn net.Conn
	send chan []byte
}

// TCPServer broadcasts frames to connected TCP clients using per-client writer goroutines.
type TCPServer struct {
	port     int
	host     string
	clients  map[*tcpClient]struct{}
	syncMtx  sync.Mutex
	listener net.Listener
	running  bool
}

func NewTCPServer(host string, port int) *TCPServer {
	tcp := &TCPServer{
		port: hostPort(port),
		host: host,
	}
	tcp.Init()
	return tcp
}

func hostPort(p int) int { return p }

func (f *TCPServer) Init() {
	f.syncMtx.Lock()
	f.clients = make(map[*tcpClient]struct{})
	f.syncMtx.Unlock()
}

func (f *TCPServer) Start() {
	f.syncMtx.Lock()
	if f.running {
		f.syncMtx.Unlock()
		return
	}
	f.running = true
	go f.loop()
	f.syncMtx.Unlock()
}

func (f *TCPServer) Stop() {
	f.syncMtx.Lock()
	f.running = false
	if f.listener != nil {
		_ = f.listener.Close()
		f.listener = nil
	}
	for c := range f.clients {
		close(c.send)
		_ = c.conn.Close()
		delete(f.clients, c)
	}
	f.syncMtx.Unlock()
}

func (f *TCPServer) removeClient(c *tcpClient) {
	f.syncMtx.Lock()
	if _, ok := f.clients[c]; ok {
		delete(f.clients, c)
		close(c.send)
		_ = c.conn.Close()
	}
	f.syncMtx.Unlock()
}

func (f *TCPServer) clientWriter(c *tcpClient) {
	defer func() {
		f.removeClient(c)
		SLog.Info("Client disconnected %s", c.conn.RemoteAddr())
	}()

	for payload := range c.send {
		n, err := c.conn.Write(payload)
		if n != len(payload) || err != nil {
			if err != nil {
				SLog.Error("%s", err)
			}
			return
		}
	}
}

func (f *TCPServer) SendData(data []byte) {
	if len(data) == 0 {
		return
	}
	// Copy once so the caller's reusable buffer cannot race with client writers.
	payload := make([]byte, len(data))
	copy(payload, data)

	f.syncMtx.Lock()
	for c := range f.clients {
		select {
		case c.send <- payload:
		default:
			// Drop packet for slow client rather than stalling the decoder.
		}
	}
	f.syncMtx.Unlock()
}

func (f *TCPServer) GetName() string {
	return "TCP Server"
}

func (f *TCPServer) isRunning() bool {
	f.syncMtx.Lock()
	defer f.syncMtx.Unlock()
	return f.running
}

func (f *TCPServer) loop() {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", f.host, f.port))
	if err != nil {
		SLog.Error("Error opening TCP Server Socket: %s\n", err)
		return
	}

	f.syncMtx.Lock()
	if !f.running {
		f.syncMtx.Unlock()
		_ = ln.Close()
		return
	}
	f.listener = ln
	f.syncMtx.Unlock()

	for f.isRunning() {
		conn, err := ln.Accept()
		if err != nil {
			if f.isRunning() {
				SLog.Error("TCP accept error: %s", err)
			}
			continue
		}

		c := &tcpClient{
			conn: conn,
			send: make(chan []byte, tcpClientQueueSize),
		}
		f.syncMtx.Lock()
		if !f.running {
			f.syncMtx.Unlock()
			_ = conn.Close()
			return
		}
		f.clients[c] = struct{}{}
		f.syncMtx.Unlock()

		go f.clientWriter(c)
		SLog.Info("Client connected from %s", conn.RemoteAddr())
	}
}
