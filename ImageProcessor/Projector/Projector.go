package Projector

import (
	"image"
	"image/color"
	"runtime"
	"sync"
)

type Projector struct {
	gc ProjectionConverter
}

func MakeProjector(gc ProjectionConverter) *Projector {
	return &Projector{
		gc: gc,
	}
}

func (p *Projector) DrawLatLonLines(src *image.RGBA, thickness int, c color.Color) {
	t0 := -thickness / 2
	t1 := thickness - t0

	for lat := p.gc.MinLatitude(); lat < p.gc.MaxLatitude(); lat += 10 {
		for lon := p.gc.MinLongitude(); lon < p.gc.MaxLongitude(); lon += 0.01 {
			x, y := p.gc.LatLon2XY(lat, lon)
			for i := -t0; i < t1; i++ {
				src.Set(x, y+i, c)
			}
		}
	}

	for lon := p.gc.MinLongitude(); lon < p.gc.MaxLongitude(); lon += 10 {
		for lat := p.gc.MinLatitude(); lat < p.gc.MaxLatitude(); lat += 0.01 {
			x, y := p.gc.LatLon2XY(lat, lon)
			for i := -t0; i < t1; i++ {
				src.Set(x, y+i, c)
			}
		}
	}
}

func (p *Projector) ReprojectLinearGray(src *image.Gray) *image.Gray {
	dst := image.NewGray(src.Bounds())
	sampler := MakeSampler2D(src)
	width := src.Bounds().Dx()
	height := src.Bounds().Dy()

	p.reprojectChunkGray(dst, sampler, 0, 0, width, height)

	return dst
}

func (p *Projector) ReprojectLinear(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	sampler := MakeSampler2D(src)
	width := src.Bounds().Dx()
	height := src.Bounds().Dy()

	p.reprojectChunk(dst, sampler, 0, 0, width, height)

	return dst
}

func (p *Projector) ReprojectLinearMultiThread(src image.Image) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	sampler := MakeSampler2D(src)
	width := src.Bounds().Dx()
	height := src.Bounds().Dy()

	workers := runtime.NumCPU() / 2
	if workers < 1 {
		workers = 1
	}
	if workers > height {
		workers = height
	}

	var wg sync.WaitGroup
	rowsPerWorker := height / workers

	for i := 0; i < workers; i++ {
		sy := i * rowsPerWorker
		ey := (i + 1) * rowsPerWorker
		if i == workers-1 {
			ey = height
		}
		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			p.reprojectChunk(dst, sampler, 0, startY, width, endY)
		}(sy, ey)
	}
	wg.Wait()

	return dst
}

func (p *Projector) ReprojectLinearMultiThreadGray(src image.Image) *image.Gray {
	dst := image.NewGray(src.Bounds())
	sampler := MakeSampler2D(src)
	width := src.Bounds().Dx()
	height := src.Bounds().Dy()

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > height {
		workers = height
	}

	var wg sync.WaitGroup
	rowsPerWorker := height / workers

	for i := 0; i < workers; i++ {
		sy := i * rowsPerWorker
		ey := (i + 1) * rowsPerWorker
		if i == workers-1 {
			ey = height
		}
		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			p.reprojectChunkGray(dst, sampler, 0, startY, width, endY)
		}(sy, ey)
	}
	wg.Wait()

	return dst
}

func (p *Projector) reprojectChunk(dst *image.RGBA, sampler *Sampler2D, sx, sy, ex, ey int) {
	dPtr := dst.Pix
	stride := dst.Stride
	width := float64(dst.Bounds().Dx())
	height := float64(dst.Bounds().Dy())

	gc := p.gc
	maxLat := gc.MaxLatitude()
	minLat := gc.MinLatitude()
	maxLon := gc.MaxLongitude()
	minLon := gc.MinLongitude()
	trimLat := gc.TrimLatitude()
	trimLon := gc.TrimLongitude()
	latStart := maxLat - trimLat
	latStep := (gc.LatitudeCoverage() - trimLat*2) / height
	lonStart := minLon + trimLon
	lonStep := (gc.LongitudeCoverage() - trimLon*2) / width

	for y := sy; y < ey; y++ {
		lat := latStart - float64(y)*latStep
		rowOff := y * stride
		latOut := lat > maxLat || lat < minLat

		for x := sx; x < ex; x++ {
			lon := lonStart + float64(x)*lonStep
			off := rowOff + x*4

			if latOut || lon > maxLon || lon < minLon {
				dPtr[off] = 0
				dPtr[off+1] = 0
				dPtr[off+2] = 0
				dPtr[off+3] = 255
			} else {
				tx, ty := gc.LatLon2XYf(lat, lon)
				c := sampler.GetPixelRGBA(tx, ty)
				dPtr[off] = c.R
				dPtr[off+1] = c.G
				dPtr[off+2] = c.B
				dPtr[off+3] = c.A
			}
		}
	}
}

func (p *Projector) reprojectChunkGray(dst *image.Gray, sampler *Sampler2D, sx, sy, ex, ey int) {
	dPtr := dst.Pix
	stride := dst.Stride
	width := float64(dst.Bounds().Dx())
	height := float64(dst.Bounds().Dy())

	gc := p.gc
	maxLat := gc.MaxLatitude()
	minLat := gc.MinLatitude()
	maxLon := gc.MaxLongitude()
	minLon := gc.MinLongitude()
	trimLat := gc.TrimLatitude()
	trimLon := gc.TrimLongitude()
	latStart := maxLat - trimLat
	latStep := (gc.LatitudeCoverage() - trimLat*2) / height
	lonStart := minLon + trimLon
	lonStep := (gc.LongitudeCoverage() - trimLon*2) / width

	for y := sy; y < ey; y++ {
		lat := latStart - float64(y)*latStep
		rowOff := y * stride
		latOut := lat > maxLat || lat < minLat

		for x := sx; x < ex; x++ {
			lon := lonStart + float64(x)*lonStep
			if latOut || lon > maxLon || lon < minLon {
				dPtr[rowOff+x] = 0
			} else {
				tx, ty := gc.LatLon2XYf(lat, lon)
				dPtr[rowOff+x] = sampler.GetPixelGray(tx, ty).Y
			}
		}
	}
}
