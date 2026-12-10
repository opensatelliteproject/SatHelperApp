package main

import (
	"path/filepath"
	"testing"

	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/ImageTools"
	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/Structs"
	"github.com/opensatelliteproject/SatHelperApp/XRIT"
)

func TestMultiSegmentAssembleGOES16Testdata(t *testing.T) {
	pattern := filepath.Join("testdata", "OR_ABI-L2-CMIPF-M3C14_G16_*.lritseg*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	if len(matches) == 0 {
		t.Fatalf("no testdata segments found matching %s", pattern)
	}

	var ms *Structs.MultiSegmentImage
	for _, f := range matches {
		xh, err := XRIT.ParseFile(f)
		if err != nil {
			t.Fatalf("XRIT.ParseFile(%s): %v", f, err)
		}
		if ms == nil {
			ms = Structs.MakeMultiSegmentImage("G16_C14_test", xh.SubProduct().ID, int(xh.SegmentIdentificationHeader.ImageID))
		}
		ms.PutSegment(f, xh)
	}

	if !ms.Done() {
		t.Fatalf("expected all segments assembled, got %d files", len(ms.Files))
	}

	err, img := ImageTools.MultiSegmentAssemble(ms)
	if err != nil {
		t.Fatalf("MultiSegmentAssemble: %v", err)
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		t.Fatalf("invalid assembled image bounds: %v", b)
	}
}
