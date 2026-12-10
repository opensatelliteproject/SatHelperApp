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

type Lut2D struct {
	lut [256][256]color.RGBA
}

func MakeLut2D(filename string) (*Lut2D, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	return MakeLut2DFromReader(f)
}

func MakeLut2DFromMemory(data []byte) (*Lut2D, error) {
	return MakeLut2DFromReader(bytes.NewReader(data))
}

func MakeLut2DFromReader(r io.Reader) (*Lut2D, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}

	b := img.Bounds()
	if b.Dx() != 256 || b.Dy() != 256 {
		return nil, fmt.Errorf("invalid dimensions %dx%d. Expected 256x256", b.Dx(), b.Dy())
	}

	lut2d := &Lut2D{}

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

	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			lut2d.lut[y][x] = color.RGBAModel.Convert(cr.At(x, y)).(color.RGBA)
		}
	}

	return lut2d, nil
}

func (l2d *Lut2D) Apply(a, b *image.Gray) (*image.RGBA, error) {
	if !a.Bounds().Eq(b.Bounds()) {
		return nil, fmt.Errorf("the images does not have same size")
	}

	s := a.Bounds()
	w, h := s.Dx(), s.Dy()
	out := image.NewRGBA(s)
	outPix := out.Pix
	aPix := a.Pix
	bPix := b.Pix
	lut := &l2d.lut

	for y := 0; y < h; y++ {
		aRow := aPix[y*a.Stride : y*a.Stride+w]
		bRow := bPix[y*b.Stride : y*b.Stride+w]
		dstRow := outPix[y*out.Stride : y*out.Stride+w*4]
		for x := 0; x < w; x++ {
			c := lut[aRow[x]][bRow[x]]
			off := x * 4
			dstRow[off] = c.R
			dstRow[off+1] = c.G
			dstRow[off+2] = c.B
			dstRow[off+3] = c.A
		}
	}

	return out, nil
}
