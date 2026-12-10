package ccsds

import (
	"testing"
)

func makeSyntheticVCDU(vcid int, counter int, payload []byte) []byte {
	frame := make([]byte, 892)
	frame[0] = 0x40
	frame[1] = byte(vcid & 0x3F)
	frame[2] = byte((counter >> 16) & 0xFF)
	frame[3] = byte((counter >> 8) & 0xFF)
	frame[4] = byte(counter & 0xFF)
	frame[5] = 0x00
	// FHP = 2047 (no packet header in this frame) unless overridden
	frame[6] = 0x07
	frame[7] = 0xFF
	copy(frame[8:], payload)
	return frame
}

func TestDemuxerFrameParsing(t *testing.T) {
	dm := MakeDemuxer()
	dm.SetTemporaryFolder(t.TempDir())
	dm.SetOutputFolder(t.TempDir())

	lostCalls := 0
	dm.SetOnFrameLost(func(channelId, currentFrame, lastFrame int) {
		lostCalls++
	})

	f1 := makeSyntheticVCDU(1, 10, nil)
	f2 := makeSyntheticVCDU(1, 12, nil) // skipped 11
	dm.WriteBytes(f1)
	dm.WriteBytes(f2)

	if lostCalls != 1 {
		t.Fatalf("expected 1 lost-frame callback, got %d", lostCalls)
	}
	if dm.framesLost[1] != 1 {
		t.Fatalf("expected 1 lost frame recorded, got %d", dm.framesLost[1])
	}
}

func BenchmarkDemuxerWriteBytes_FillFrames(b *testing.B) {
	dm := MakeDemuxer()
	dm.SetTemporaryFolder(b.TempDir())
	dm.SetOutputFolder(b.TempDir())

	frame := makeSyntheticVCDU(63, 0, nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		frame[4] = byte(i & 0xFF)
		dm.WriteBytes(frame)
	}
}
