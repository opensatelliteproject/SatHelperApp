package ImageTools

import (
	"bufio"
	"bytes"
	"fmt"
	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/ImageData"
	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/MapCutter"
	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/MapDrawer"
	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/Projector"
	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor/Structs"
	"github.com/opensatelliteproject/SatHelperApp/Logger"
	"github.com/opensatelliteproject/SatHelperApp/Tools"
	"github.com/opensatelliteproject/SatHelperApp/XRIT"
	"github.com/opensatelliteproject/SatHelperApp/XRIT/Geo"
	"github.com/opensatelliteproject/SatHelperApp/XRIT/PacketData"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path"
	"strings"
)

var saveNoMap = false
var saveNoProj = false

func SetSaveNoMap(s bool) {
	saveNoMap = s
}

func SetSaveNoProj(s bool) {
	saveNoProj = s
}

func DrawGray8At(data []byte, px, py int, image *image.Gray) {
	b := image.Bounds()
	p := b.Dx()*py + px

	copy(image.Pix[p:], data)
}

func MultiSegmentAssemble(msi *Structs.MultiSegmentImage) (error, image.Image) {
	width := int(msi.FirstSegmentHeader.SegmentIdentificationHeader.MaxColumns)
	height := int(msi.FirstSegmentHeader.SegmentIdentificationHeader.MaxRows)

	if width == 0 || height == 0 {
		// COMS-1 for example doesn't have so we sum up the sizes
		w := int(msi.FirstSegmentHeader.ImageStructureHeader.Columns)
		h := int(msi.FirstSegmentHeader.ImageStructureHeader.Lines) * int(msi.FirstSegmentHeader.SegmentIdentificationHeader.MaxSegments)

		if width == 0 {
			width = w
		}
		if height == 0 {
			height = h
		}
	}

	img := image.NewGray(image.Rect(0, 0, width, height))

	for _, filename := range msi.Files {
		xh, err := XRIT.ParseFile(filename)
		if err != nil {
			return err, nil
		}

		if xh.PrimaryHeader.FileTypeCode != PacketData.IMAGE {
			return fmt.Errorf("the specified file is not an image container"), nil
		}

		offset := xh.PrimaryHeader.HeaderLength

		f, err := os.Open(filename)
		if err != nil {
			return err, nil
		}

		_, err = f.Seek(int64(offset), io.SeekStart)
		if err != nil {
			_ = f.Close()
			return err, nil
		}

		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			return err, nil
		}

		px := int(xh.SegmentIdentificationHeader.StartColumn)
		py := int(xh.SegmentIdentificationHeader.StartLine)

		// COMS-1 JPG Image
		if xh.Compression() == PacketData.JPEG {
			b := bytes.NewReader(data)
			im, err := jpeg.Decode(b)
			if err != nil {
				return err, nil
			}
			draw.Draw(img, im.Bounds().Add(image.Pt(px, py)), im, im.Bounds().Min, draw.Src)
		} else {
			DrawGray8At(data, px, py, img)
		}
	}

	return nil, img
}

var fastPNGEncoder = png.Encoder{
	CompressionLevel: png.BestSpeed,
}

func SaveImage(filename string, img image.Image) error {
	f, err := os.Create(filename)
	if err != nil {
		SLog.Error("Error creating file %s: %s\n", filename, err)
		return err
	}
	defer f.Close()

	bw := bufio.NewWriterSize(f, 64*1024)
	if err := fastPNGEncoder.Encode(bw, img); err != nil {
		return err
	}

	return bw.Flush()
}

func GetNoMapName(filename, extra string) string {
	// Remove file timestamp
	if extra != "" {
		return filename[:len(filename)-16] + "-" + extra + "-nomap.png"
	}
	return filename[:len(filename)-16] + "-nomap.png"
}
func GetNoProjName(filename, extra string) string {
	// Remove file timestamp
	if extra != "" {
		return filename[:len(filename)-16] + "-" + extra + "-noproj.png"
	}
	return filename[:len(filename)-16] + "-noproj.png"
}

func DumpCutRegion(msi *Structs.MultiSegmentImage, mapDrawer *MapDrawer.MapDrawer, mapCutter *MapCutter.MapCutter, visCurve *CurveManipulator, reproject bool, enhance bool, metadata bool, cutRegions []string) error {
	if mapCutter == nil || len(cutRegions) == 0 {
		return fmt.Errorf("no regions to cut")
	}

	folder := path.Dir(msi.FirstSegmentFilename)
	pending := make([]string, 0, len(cutRegions))
	for _, region := range cutRegions {
		newFilename := path.Join(folder, fmt.Sprintf("%s-%s.png", msi.Name, region))
		if Tools.Exists(newFilename) {
			SLog.Info("File %s already exists, skipping...", newFilename)
			continue
		}
		pending = append(pending, region)
	}
	if len(pending) == 0 {
		return nil
	}

	err, img := MultiSegmentAssemble(msi)
	if err != nil {
		return err
	}

	gc, err := Geo.MakeGeoConverterFromXRIT(msi.FirstSegmentHeader)
	if err != nil {
		return err
	}

	if strings.Contains(msi.Name, "C02_") { // Only on visible channels
		err = visCurve.ApplyCurve(img)
		if err != nil {
			SLog.Error("Error applying curve to visible image: %s", err)
		}
		enhance = false
	}

	imgRGBA := image.NewRGBA(img.Bounds())
	draw.Draw(imgRGBA, img.Bounds(), img, img.Bounds().Min, draw.Src)

	satLut := msi.FirstSegmentHeader.TemperatureLUT
	enh := MakeImageEnhancer(ImageData.DefaultMinimumTemperature, ImageData.DefaultMaximumTemperature, satLut, ImageData.TemperatureScaleLUT, false)

	if enhance {
		imgRGBA, err = enh.EnhanceWithLUT(imgRGBA)
		if err != nil {
			SLog.Error("Error enhancing image %s: %s", msi.Name, err)
		}
	}

	if reproject {
		SLog.Debug("Reprojecting Image to Linear")
		proj := Projector.MakeProjector(gc)
		imgRGBA = proj.ReprojectLinearMultiThread(imgRGBA)
		gc = Projector.MakeLinearConverter(imgRGBA.Bounds().Dx(), imgRGBA.Bounds().Dy(), gc)
	}

	if mapDrawer != nil {
		SLog.Debug("Map Drawer enabled. Drawing maps...")
		mapDrawer.DrawMap(imgRGBA, gc)
	}

	for _, region := range pending {
		s, err := mapCutter.GetSection(region)
		if err != nil {
			SLog.Error("Error processing region %s: %s", region, err)
			continue
		}

		cutImg, err := mapCutter.CutMap(region, imgRGBA, gc)
		if err != nil {
			SLog.Error("Error cutting region %s: %s", region, err)
			continue
		}
		cutRGBA := cutImg.(*image.RGBA)

		newFilename := path.Join(folder, fmt.Sprintf("%s-%s.png", msi.Name, region))
		newFilenameEnhanced := path.Join(folder, fmt.Sprintf("%s-%s-enhanced.png", msi.Name, region))

		if metadata {
			var metaImg *image.RGBA
			if enhance {
				metaImg, err = enh.DrawMeta(s.Name, cutRGBA, msi.FirstSegmentHeader)
			} else {
				metaImg, err = enh.DrawMetaWithoutScale(s.Name, cutRGBA, msi.FirstSegmentHeader)
			}
			if err != nil {
				SLog.Error("Error drawing metadata on %s: %s", newFilenameEnhanced, err)
			}
			if metaImg != nil {
				cutRGBA = metaImg
			}
		}

		if enhance {
			err = SaveImage(newFilenameEnhanced, cutRGBA)
		} else {
			err = SaveImage(newFilename, cutRGBA)
		}
		if err != nil {
			SLog.Error("Error saving region %s: %s", region, err)
		}
	}

	return nil
}

func DumpMultiSegment(msi *Structs.MultiSegmentImage, mapDrawer *MapDrawer.MapDrawer, visCurve *CurveManipulator, reproject bool, enhance bool, metadata bool) (error, string) {
	folder := path.Dir(msi.FirstSegmentFilename)

	newFilename := path.Join(folder, msi.Name+".png")
	newFilenameNoMap := path.Join(folder, GetNoMapName(msi.Name, ""))
	newFilenameNoProj := path.Join(folder, GetNoProjName(msi.Name, ""))
	newFilenameEnhanced := path.Join(folder, msi.Name+"-enhanced.png")

	if Tools.Exists(newFilename) {
		SLog.Info("File %s already exists, skipping...", newFilename)
		return nil, newFilename
	}

	err, img := MultiSegmentAssemble(msi)
	if err != nil {
		return err, ""
	}

	gc, err := Geo.MakeGeoConverterFromXRIT(msi.FirstSegmentHeader)
	if err != nil {
		return err, ""
	}

	metaName := path.Join(folder, msi.Name+".json")
	err = os.WriteFile(metaName, []byte(msi.FirstSegmentHeader.ToJSON()), 0644)
	if err != nil {
		SLog.Error("Cannot write Meta file %s: %s", metaName, err)
	}

	if strings.Contains(newFilename, "C02_") { // Only on visible channels
		err = visCurve.ApplyCurve(img)
		if err != nil {
			SLog.Error("Error applying curve to visible image: %s", err)
		}
		enhance = false
	}

	if mapDrawer != nil && saveNoMap && !Tools.Exists(newFilenameNoMap) {
		SLog.Debug("Saving No Map Image: %s", newFilenameNoMap)
		err := SaveImage(newFilenameNoMap, img)
		if err != nil {
			SLog.Error("Error saving %s: %s", newFilenameNoMap, err)
		}
	}

	imgRGBA := image.NewRGBA(img.Bounds())
	draw.Draw(imgRGBA, img.Bounds(), img, img.Bounds().Min, draw.Src)

	satLut := msi.FirstSegmentHeader.TemperatureLUT

	enh := MakeImageEnhancer(ImageData.DefaultMinimumTemperature, ImageData.DefaultMaximumTemperature, satLut, ImageData.TemperatureScaleLUT, false)

	if enhance {
		imgRGBA, err = enh.EnhanceWithLUT(imgRGBA)
		if err != nil {
			SLog.Error("Error enhancing image %s: %s", newFilenameNoMap, err)
		} else {
			img = imgRGBA
		}
	}

	if reproject {
		if saveNoProj && !Tools.Exists(newFilenameNoProj) {
			SLog.Debug("Saving No Projection Image: %s", newFilenameNoProj)
			err := SaveImage(newFilenameNoProj, img)
			if err != nil {
				SLog.Error("Error saving %s: %s", newFilenameNoProj, err)
			}
		}
		SLog.Debug("Reprojecting Image to Linear")

		proj := Projector.MakeProjector(gc)
		imgRGBA = proj.ReprojectLinearMultiThread(imgRGBA)
		img = imgRGBA
		gc = Projector.MakeLinearConverter(imgRGBA.Bounds().Dx(), imgRGBA.Bounds().Dy(), gc)
	}

	if mapDrawer != nil {
		SLog.Debug("Map Drawer enabled. Drawing maps...")
		mapDrawer.DrawMap(imgRGBA, gc)
		img = imgRGBA
	}

	if metadata {
		if enhance {
			imgRGBA, err = enh.DrawMeta("", imgRGBA, msi.FirstSegmentHeader)
			if err != nil {
				SLog.Error("Error drawing metadata on %s: %s", newFilenameEnhanced, err)
			}
		} else {
			imgRGBA, err = enh.DrawMetaWithoutScale("", imgRGBA, msi.FirstSegmentHeader)
			if err != nil {
				SLog.Error("Error drawing metadata on %s: %s", newFilenameEnhanced, err)
			}
		}
		if imgRGBA != nil {
			img = imgRGBA
		}
	}

	if enhance {
		err = SaveImage(newFilenameEnhanced, img)
	} else {
		err = SaveImage(newFilename, img)
	}

	if err != nil {
		return err, ""
	}

	return nil, newFilename
}
