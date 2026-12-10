package ImageTools

import (
	"image"
	"image/color"
	"testing"

	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/ImageData"
)

func TestEmbeddedAssetsLoad(t *testing.T) {
	assets := []string{
		"FreeMono.ttf",
		"ne_50m_admin_0_countries.shp",
		"ne_50m_admin_0_countries.dbf",
		"ne_50m_admin_1_states_provinces.shp",
		"ne_50m_admin_1_states_provinces.dbf",
		"wx-star.com_GOES-R_ABI_False-Color-LUT.png",
	}
	for _, name := range assets {
		data, err := ImageData.Asset(name)
		if err != nil {
			t.Fatalf("Asset(%q) failed: %v", name, err)
		}
		if len(data) == 0 {
			t.Fatalf("Asset(%q) returned empty slice", name)
		}
	}
}

func TestLut1DApply(t *testing.T) {
	colors := make([]color.Color, 256)
	for i := 0; i < 256; i++ {
		colors[i] = color.RGBA{R: uint8(i), G: uint8(255 - i), B: uint8(i / 2), A: 255}
	}
	lut, err := MakeLut1DFromColors(colors)
	if err != nil {
		t.Fatalf("MakeLut1DFromColors: %v", err)
	}

	gray := image.NewGray(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			gray.SetGray(x, y, color.Gray{Y: uint8(y*16 + x)})
		}
	}

	out, err := lut.ApplyFromGray(gray)
	if err != nil {
		t.Fatalf("ApplyFromGray: %v", err)
	}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			idx := uint8(y*16 + x)
			got := out.RGBAAt(x, y)
			want := color.RGBA{R: idx, G: 255 - idx, B: idx / 2, A: 255}
			if got != want {
				t.Fatalf("pixel (%d,%d): got %v want %v", x, y, got, want)
			}
		}
	}
}

func TestFalseColorLut2DApply(t *testing.T) {
	lut := GetFalseColorLUT()
	if lut == nil {
		t.Fatal("GetFalseColorLUT returned nil")
	}
	vis := image.NewGray(image.Rect(0, 0, 64, 64))
	ir := image.NewGray(image.Rect(0, 0, 64, 64))
	for i := range vis.Pix {
		vis.Pix[i] = uint8(i & 0xFF)
		ir.Pix[i] = uint8((i * 3) & 0xFF)
	}
	out, err := lut.Apply(vis, ir)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if out.Bounds() != vis.Bounds() {
		t.Fatalf("unexpected bounds: %v", out.Bounds())
	}
}

func BenchmarkLut1DApplyFromRGBA_1024(b *testing.B) {
	colors := make([]color.Color, 256)
	for i := 0; i < 256; i++ {
		colors[i] = color.RGBA{R: uint8(i), G: uint8(255 - i), B: 128, A: 255}
	}
	lut, _ := MakeLut1DFromColors(colors)
	src := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	for i := 0; i < len(src.Pix); i += 4 {
		src.Pix[i] = uint8(i & 0xFF)
		src.Pix[i+3] = 255
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = lut.ApplyFromRGBA(src)
	}
}

func BenchmarkLut2DApply_1024(b *testing.B) {
	lut := GetFalseColorLUT()
	vis := image.NewGray(image.Rect(0, 0, 1024, 1024))
	ir := image.NewGray(image.Rect(0, 0, 1024, 1024))
	for i := range vis.Pix {
		vis.Pix[i] = uint8(i & 0xFF)
		ir.Pix[i] = uint8((i * 3) & 0xFF)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = lut.Apply(vis, ir)
	}
}
