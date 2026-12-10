package Projector

import (
	"image"
	"image/color"
)

type Sampler2D struct {
	numChannels int
	stride      int
	width       int
	height      int
	pixData     []byte
}

func MakeSampler2D(img image.Image) *Sampler2D {
	o := &Sampler2D{}

	switch v := img.(type) {
	case *image.RGBA:
		o.numChannels = 4
		o.pixData = v.Pix
		o.stride = v.Stride
		o.width = v.Bounds().Dx()
		o.height = v.Bounds().Dy()
	case *image.Gray:
		o.numChannels = 1
		o.pixData = v.Pix
		o.stride = v.Stride
		o.width = v.Bounds().Dx()
		o.height = v.Bounds().Dy()
	default:
		panic("image type not supported")
	}

	return o
}

func (s *Sampler2D) GetPixelGray(x, y float64) color.Gray {
	if x < 0 || y < 0 {
		return color.Gray{}
	}
	return color.Gray{
		Y: BilinearInterp(s.pixData, x, y, s.stride, s.numChannels, 0),
	}
}

// GetPixelRGBA performs bilinear interpolation returning a value color.RGBA with zero heap allocations.
func (s *Sampler2D) GetPixelRGBA(x, y float64) color.RGBA {
	if x < 0 || y < 0 {
		return color.RGBA{A: 255}
	}

	rx := int(x)
	ry := int(y)
	if rx >= s.width || ry >= s.height {
		return color.RGBA{A: 255}
	}

	fracX := x - float64(rx)
	fracY := y - float64(ry)
	data := s.pixData
	stride := s.stride
	nc := s.numChannels

	if fracX == 0 && fracY == 0 {
		idx := ry*stride + rx*nc
		if nc == 4 && idx+3 < len(data) {
			return color.RGBA{R: data[idx], G: data[idx+1], B: data[idx+2], A: data[idx+3]}
		}
		if nc == 1 && idx < len(data) {
			v := data[idx]
			return color.RGBA{R: v, G: v, B: v, A: 255}
		}
		return color.RGBA{A: 255}
	}

	invFracX := 1 - fracX
	invFracY := 1 - fracY
	w00 := invFracX * invFracY
	w10 := fracX * invFracY
	w01 := invFracX * fracY
	w11 := fracX * fracY

	rx1 := rx + 1
	ry1 := ry + 1
	row0 := ry * stride
	row1 := ry1 * stride

	if nc == 4 {
		i00 := row0 + rx*4
		i10 := row0 + rx1*4
		i01 := row1 + rx*4
		i11 := row1 + rx1*4
		maxIdx := len(data) - 4

		if rx1 < s.width && ry1 < s.height && i11 <= maxIdx {
			return color.RGBA{
				R: byte(float64(data[i00])*w00 + float64(data[i10])*w10 + float64(data[i01])*w01 + float64(data[i11])*w11),
				G: byte(float64(data[i00+1])*w00 + float64(data[i10+1])*w10 + float64(data[i01+1])*w01 + float64(data[i11+1])*w11),
				B: byte(float64(data[i00+2])*w00 + float64(data[i10+2])*w10 + float64(data[i01+2])*w01 + float64(data[i11+2])*w11),
				A: byte(float64(data[i00+3])*w00 + float64(data[i10+3])*w10 + float64(data[i01+3])*w01 + float64(data[i11+3])*w11),
			}
		}

		var r, g, b, a float64
		if i00 <= maxIdx {
			r += float64(data[i00]) * w00
			g += float64(data[i00+1]) * w00
			b += float64(data[i00+2]) * w00
			a += float64(data[i00+3]) * w00
		}
		if rx1 < s.width && i10 <= maxIdx {
			r += float64(data[i10]) * w10
			g += float64(data[i10+1]) * w10
			b += float64(data[i10+2]) * w10
			a += float64(data[i10+3]) * w10
		}
		if ry1 < s.height && i01 <= maxIdx {
			r += float64(data[i01]) * w01
			g += float64(data[i01+1]) * w01
			b += float64(data[i01+2]) * w01
			a += float64(data[i01+3]) * w01
		}
		if rx1 < s.width && ry1 < s.height && i11 <= maxIdx {
			r += float64(data[i11]) * w11
			g += float64(data[i11+1]) * w11
			b += float64(data[i11+2]) * w11
			a += float64(data[i11+3]) * w11
		}
		return color.RGBA{R: byte(r), G: byte(g), B: byte(b), A: byte(a)}
	}

	if nc == 1 {
		i00 := row0 + rx
		i10 := row0 + rx1
		i01 := row1 + rx
		i11 := row1 + rx1
		var v float64
		if i00 < len(data) {
			v += float64(data[i00]) * w00
		}
		if rx1 < s.width && i10 < len(data) {
			v += float64(data[i10]) * w10
		}
		if ry1 < s.height && i01 < len(data) {
			v += float64(data[i01]) * w01
		}
		if rx1 < s.width && ry1 < s.height && i11 < len(data) {
			v += float64(data[i11]) * w11
		}
		bv := byte(v)
		return color.RGBA{R: bv, G: bv, B: bv, A: 255}
	}

	return color.RGBA{A: 255}
}

func (s *Sampler2D) GetPixel(x, y float64) color.Color {
	return s.GetPixelRGBA(x, y)
}

func BilinearInterp(data []byte, x, y float64, mw int, numChannels, colorChannel int) byte {
	rx := int(x)
	ry := int(y)
	fracX := x - float64(rx)
	fracY := y - float64(ry)

	if fracX == 0 && fracY == 0 {
		return valueAtImage(data, rx, ry, mw, numChannels, colorChannel)
	}

	invFracX := 1 - fracX
	invFracY := 1 - fracY

	a := valueAtImageF(data, rx, ry, mw, numChannels, colorChannel)
	b := valueAtImageF(data, rx+1, ry, mw, numChannels, colorChannel)
	c := valueAtImageF(data, rx, ry+1, mw, numChannels, colorChannel)
	d := valueAtImageF(data, rx+1, ry+1, mw, numChannels, colorChannel)

	v := (a*invFracX+b*fracX)*invFracY + (c*invFracX+d*fracX)*fracY

	return byte(v)
}

func valueAtImageF(data []byte, x, y, mw, numChannels, colorChannel int) float64 {
	return float64(valueAtImage(data, x, y, mw, numChannels, colorChannel))
}

func valueAtImage(data []byte, x, y, mw, numChannels, colorChannel int) byte {
	px := y*mw + x*numChannels + colorChannel
	if px < 0 || px >= len(data) {
		return 0
	}
	return data[px]
}
