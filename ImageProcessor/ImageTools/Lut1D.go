package ImageTools

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"os"
	"reflect"
)

type Lut1D struct {
	lut [256]color.RGBA
}

func MakeLut1D(filename string) (*Lut1D, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	return MakeLut1DFromReader(f)
}

func MakeLut1DFromMemory(data []byte) (*Lut1D, error) {
	return MakeLut1DFromReader(bytes.NewReader(data))
}

func MakeLut1DFromColors(colors []color.Color) (*Lut1D, error) {
	if len(colors) != 256 {
		return nil, fmt.Errorf("invalid dimension %d. Expected 256", len(colors))
	}

	l := &Lut1D{}
	for i, c := range colors {
		l.lut[i] = color.RGBAModel.Convert(c).(color.RGBA)
	}

	return l, nil
}

func MakeLut1DFromReader(r io.Reader) (*Lut1D, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}

	b := img.Bounds()
	if b.Dx() != 256 || b.Dy() != 1 {
		return nil, fmt.Errorf("invalid dimensions %dx%d. Expected 256x1", b.Dx(), b.Dy())
	}

	lut1d := &Lut1D{}

	var cr ColorReader
	switch v := img.(type) {
	case *image.NRGBA:
		o := image.NewRGBA(v.Bounds())
		draw.Draw(o, v.Bounds(), v, v.Bounds().Min, draw.Src)
		cr = o
	case *image.RGBA:
		cr = v
	case *image.Gray:
		cr = v
	default:
		return nil, fmt.Errorf("invalid image type: %s", reflect.TypeOf(img))
	}

	for x := 0; x < 256; x++ {
		lut1d.lut[x] = color.RGBAModel.Convert(cr.At(x, 0)).(color.RGBA)
	}

	return lut1d, nil
}

func (l1d *Lut1D) ApplyFromGray(a *image.Gray) (*image.RGBA, error) {
	s := a.Bounds()
	w, h := s.Dx(), s.Dy()
	out := image.NewRGBA(s)
	outPix := out.Pix
	aPix := a.Pix
	lut := &l1d.lut

	for y := 0; y < h; y++ {
		srcRow := aPix[y*a.Stride : y*a.Stride+w]
		dstRow := outPix[y*out.Stride : y*out.Stride+w*4]
		for x, idx := range srcRow {
			c := lut[idx]
			off := x * 4
			dstRow[off] = c.R
			dstRow[off+1] = c.G
			dstRow[off+2] = c.B
			dstRow[off+3] = c.A
		}
	}

	return out, nil
}

func (l1d *Lut1D) ApplyFromRGBA(a *image.RGBA) (*image.RGBA, error) {
	s := a.Bounds()
	w, h := s.Dx(), s.Dy()
	out := image.NewRGBA(s)
	outPix := out.Pix
	aPix := a.Pix
	lut := &l1d.lut

	for y := 0; y < h; y++ {
		srcOff := y * a.Stride
		dstOff := y * out.Stride
		for x := 0; x < w; x++ {
			c := lut[aPix[srcOff]]
			outPix[dstOff] = c.R
			outPix[dstOff+1] = c.G
			outPix[dstOff+2] = c.B
			outPix[dstOff+3] = c.A
			srcOff += 4
			dstOff += 4
		}
	}

	return out, nil
}
