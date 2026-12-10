package ccsds

import (
	"bufio"
	"os"
	"time"

	"github.com/opensatelliteproject/SatHelperApp/XRIT"
)

const MSDUTimeout = 15 * 60 // 15 minutes

type MSDUInfo struct {
	APID             int
	ReceivedTime     time.Time
	FileName         string
	LastPacketNumber int
	Header           *XRIT.Header

	file   *os.File
	writer *bufio.Writer
}

func MakeMSDUInfo() *MSDUInfo {
	return &MSDUInfo{
		ReceivedTime: time.Now(),
	}
}

func (mi *MSDUInfo) Expired() bool {
	return time.Since(mi.ReceivedTime).Seconds() > MSDUTimeout
}

func (mi *MSDUInfo) Refresh() {
	mi.ReceivedTime = time.Now()
}

func (mi *MSDUInfo) CloseFile() error {
	var firstErr error
	if mi.writer != nil {
		if err := mi.writer.Flush(); err != nil && firstErr == nil {
			firstErr = err
		}
		mi.writer = nil
	}
	if mi.file != nil {
		if err := mi.file.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		mi.file = nil
	}
	return firstErr
}
