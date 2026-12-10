package ccsds

import (
	"testing"
)

func TestRicePureGoZeroBlock(t *testing.T) {
	// Zero-block of 16 samples with NN reference = 42:
	// id=000 (3 bits), ext=0 (1 bit), ref=42 (00101010, 8 bits), ros=1 (1 zero block -> 1 bit)
	// Bits: 000 0 00101010 1 -> 00000010 10101000 = 0x02, 0xA8
	in := []byte{0x02, 0xA8}
	got, err := NOAARiceDecompress(in, 8, 16, 16, RiceAllowK13Mask|RiceMSBMask|RiceNNMask)
	if err != nil {
		t.Fatalf("NOAARiceDecompress failed: %v", err)
	}
	if len(got) != 16 {
		t.Fatalf("len = %d, want 16", len(got))
	}
	for i, b := range got {
		if b != 42 {
			t.Fatalf("pixel %d = %d, want 42", i, b)
		}
	}
}

func TestRicePureGoSplitSampleK0(t *testing.T) {
	// Block of 4 samples with NN ref=100, deltas=[0, 2, 1] -> pixels=[100, 100, 101, 100]
	// id=001 (k=0), ref=100 (01100100), FS(0)=1, FS(2)=001, FS(1)=01
	// Bits: 001 01100100 1 001 01 -> 00101100 10010010 10000000 = 0x2C, 0x92, 0x80
	in := []byte{0x2C, 0x92, 0x80}
	got, err := NOAARiceDecompress(in, 8, 4, 4, RiceAllowK13Mask|RiceMSBMask|RiceNNMask)
	if err != nil {
		t.Fatalf("NOAARiceDecompress failed: %v", err)
	}
	want := []byte{100, 100, 101, 100}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pixel %d = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestRicePureGoUncompressed(t *testing.T) {
	// Block of 3 samples with NN disabled, id=111 (uncompressed), raw bytes 10, 20, 30
	// Bits: 111 00001010 00010100 00011110 -> 11100001 01000010 10000011 11000000 = 0xE1, 0x42, 0x83, 0xC0
	in := []byte{0xE1, 0x42, 0x83, 0xC0}
	got, err := NOAARiceDecompress(in, 8, 3, 3, RiceAllowK13Mask|RiceMSBMask)
	if err != nil {
		t.Fatalf("NOAARiceDecompress failed: %v", err)
	}
	want := []byte{10, 20, 30}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pixel %d = %d, want %d", i, got[i], want[i])
		}
	}
}
