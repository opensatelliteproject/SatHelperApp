package Demuxer

import (
	"fmt"
	"net"
	"sync"

	SLog "github.com/opensatelliteproject/SatHelperApp/Logger"
)

const udpQueueSize = 64

type UDPServer struct {
	port    int
	host    string
	syncMtx sync.Mutex
	running bool
	sendCh  chan []byte
	stopCh  chan struct{}
	conn    *net.UDPConn
	target  *net.UDPAddr
}

func NewUDPServer(host string, port int) *UDPServer {
	udp := &UDPServer{
		port: port,
		host: host,
	}
	udp.Init()
	return udp
}

func (f *UDPServer) Init() {
	f.sendCh = make(chan []byte, udpQueueSize)
	f.stopCh = make(chan struct{})
}

func (f *UDPServer) Start() {
	f.syncMtx.Lock()
	if f.running {
		f.syncMtx.Unlock()
		return
	}
	f.running = true
	f.stopCh = make(chan struct{})
	go f.loop()
	f.syncMtx.Unlock()
}

func (f *UDPServer) Stop() {
	f.syncMtx.Lock()
	if !f.running {
		f.syncMtx.Unlock()
		return
	}
	f.running = false
	close(f.stopCh)
	f.syncMtx.Unlock()
}

func (f *UDPServer) SendData(data []byte) {
	if len(data) == 0 {
		return
	}
	payload := make([]byte, len(data))
	copy(payload, data)

	select {
	case f.sendCh <- payload:
	default:
		// Drop constellation frame if UDP sender is backed up.
	}
}

func (f *UDPServer) GetName() string {
	return "UDP Server"
}

func (f *UDPServer) loop() {
	SLog.Info("Starting UDP Server at port %d", f.port)
	serverAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", 9001))
	if err != nil {
		SLog.Error("Error opening UDP Server Socket: %s\n", err)
		return
	}

	ln, err := net.ListenUDP("udp", serverAddr)
	if err != nil {
		SLog.Error("Error opening UDP Server Socket: %s\n", err)
		return
	}
	defer ln.Close()

	target, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", f.host, f.port))
	if err != nil {
		SLog.Error("Error opening UDP Server Socket: %s\n", err)
		return
	}

	f.syncMtx.Lock()
	f.conn = ln
	f.target = target
	stopCh := f.stopCh
	f.syncMtx.Unlock()

	SLog.Info("UDP Server Started")

	for {
		select {
		case <-stopCh:
			return
		case payload := <-f.sendCh:
			if _, err := ln.WriteToUDP(payload, target); err != nil {
				SLog.Error("Error sending payload to client: %s", err)
			}
		}
	}
}
