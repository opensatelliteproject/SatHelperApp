package Projector

import (
	"image"
	"image/color"
	"testing"
)

type mockConverter struct {
	w, h int
}

func (m *mockConverter) LatLon2XY(lat, lon float64) (int, int) {
	x, y := m.LatLon2XYf(lat, lon)
	return int(x), int(y)
}

func (m *mockConverter) LatLon2XYf(lat, lon float64) (float64, float64) {
	x := ((lon - m.MinLongitude()) / m.LongitudeCoverage()) * float64(m.w-1)
	y := ((m.MaxLatitude() - lat) / m.LatitudeCoverage()) * float64(m.h-1)
	return x, y
}

func (m *mockConverter) XY2LatLon(x, y int) (float64, float64) { return 0, 0 }
func (m *mockConverter) Hash() string                          { return "mock" }
func (m *mockConverter) ColumnOffset() int                     { return m.w / 2 }
func (m *mockConverter) LineOffset() int                       { return m.h / 2 }
func (m *mockConverter) CropLeft() int                         { return 0 }
func (m *mockConverter) MaxLatitude() float64                  { return 79 }
func (m *mockConverter) MinLatitude() float64                  { return -79 }
func (m *mockConverter) MaxLongitude() float64                 { return 4 }
func (m *mockConverter) MinLongitude() float64                 { return -154 }
func (m *mockConverter) LatitudeCoverage() float64             { return 158 }
func (m *mockConverter) LongitudeCoverage() float64            { return 158 }
func (m *mockConverter) TrimLongitude() float64                { return 16 }
func (m *mockConverter) TrimLatitude() float64                 { return 16 }

func makeTestRGBA(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(x & 0xFF),
				G: uint8(y & 0xFF),
				B: uint8((x + y) & 0xFF),
				A: 255,
			})
		}
	}
	return img
}

func makeTestGray(w, h int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetGray(x, y, color.Gray{Y: uint8((x + y) & 0xFF)})
		}
	}
	return img
}

func TestReprojectLinearMatchesMultiThread(t *testing.T) {
	const w, h = 128, 128
	src := makeTestRGBA(w, h)
	proj := MakeProjector(&mockConverter{w: w, h: h})

	single := proj.ReprojectLinear(src)
	multi := proj.ReprojectLinearMultiThread(src)

	if len(single.Pix) != len(multi.Pix) {
		t.Fatalf("pixel buffer length mismatch: %d vs %d", len(single.Pix), len(multi.Pix))
	}
	for i := range single.Pix {
		if single.Pix[i] != multi.Pix[i] {
			t.Fatalf("pixel mismatch at byte %d: single=%d multi=%d", i, single.Pix[i], multi.Pix[i])
		}
	}
}

func TestReprojectLinearGrayMatchesMultiThread(t *testing.T) {
	const w, h = 128, 128
	src := makeTestGray(w, h)
	proj := MakeProjector(&mockConverter{w: w, h: h})

	single := proj.ReprojectLinearGray(src)
	multi := proj.ReprojectLinearMultiThreadGray(src)

	for i := range single.Pix {
		if single.Pix[i] != multi.Pix[i] {
			t.Fatalf("pixel mismatch at byte %d: single=%d multi=%d", i, single.Pix[i], multi.Pix[i])
		}
	}
}

func BenchmarkReprojectLinear_512(b *testing.B) {
	const w, h = 512, 512
	src := makeTestRGBA(w, h)
	proj := MakeProjector(&mockConverter{w: w, h: h})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = proj.ReprojectLinear(src)
	}
}

func BenchmarkReprojectLinearMultiThread_512(b *testing.B) {
	const w, h = 512, 512
	src := makeTestRGBA(w, h)
	proj := MakeProjector(&mockConverter{w: w, h: h})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = proj.ReprojectLinearMultiThread(src)
	}
}

func BenchmarkReprojectLinearMultiThreadGray_512(b *testing.B) {
	const w, h = 512, 512
	src := makeTestGray(w, h)
	proj := MakeProjector(&mockConverter{w: w, h: h})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = proj.ReprojectLinearMultiThreadGray(src)
	}
}
