package ccsds

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"runtime"
	"strconv"
	"sync"

	"github.com/opensatelliteproject/SatHelperApp/ImageProcessor"
	SLog "github.com/opensatelliteproject/SatHelperApp/Logger"
	"github.com/opensatelliteproject/SatHelperApp/XRIT"
	"github.com/opensatelliteproject/SatHelperApp/XRIT/PacketData"
	"github.com/opensatelliteproject/goaec/szwrap"
)

const fileAssemblerWriteBufSize = 64 * 1024

type postHandleJob struct {
	newPath string
	outBase string
	vcid    int
}

type FileAssembler struct {
	sync.Mutex
	tmpFolder   string
	outFolder   string
	msduCache   map[int]*MSDUInfo
	createdDirs map[string]struct{}
	ip          *ImageProcessor.ImageProcessor

	workerOnce sync.Once
	jobs       chan postHandleJob
}

func MakeFileAssembler() *FileAssembler {
	return &FileAssembler{
		tmpFolder:   "tmp",
		outFolder:   "out",
		msduCache:   make(map[int]*MSDUInfo),
		createdDirs: make(map[string]struct{}),
		ip:          ImageProcessor.MakeImageProcessor(),
	}
}

func (fa *FileAssembler) ensureWorkers() {
	fa.workerOnce.Do(func() {
		workers := runtime.NumCPU() / 2
		if workers < 1 {
			workers = 1
		}
		if workers > 4 {
			workers = 4
		}
		fa.jobs = make(chan postHandleJob, 128)
		for i := 0; i < workers; i++ {
			go func() {
				for job := range fa.jobs {
					PostHandleFile(job.newPath, job.outBase, job.vcid, fa.ip)
				}
			}()
		}
	})
}

func (fa *FileAssembler) ensureDir(dir string) {
	if _, ok := fa.createdDirs[dir]; ok {
		return
	}
	if err := os.MkdirAll(dir, 0755); err == nil {
		fa.createdDirs[dir] = struct{}{}
	}
}

func (fa *FileAssembler) SetTemporaryFolder(folder string) {
	fa.tmpFolder = folder
	fa.createdDirs = make(map[string]struct{})
}

func (fa *FileAssembler) SetOutputFolder(folder string) {
	fa.outFolder = folder
	fa.createdDirs = make(map[string]struct{})
}

func (fa *FileAssembler) SetDrawMap(drawMap bool) {
	fa.ip.SetDrawMap(drawMap)
}

func (fa *FileAssembler) SetReprojectImages(reproject bool) {
	fa.ip.SetReproject(reproject)
}

func (fa *FileAssembler) SetFalseColor(fsclr bool) {
	fa.ip.SetFalseColor(fsclr)
}

func (fa *FileAssembler) SetMetaFrame(meta bool) {
	fa.ip.SetMetadata(meta)
}

func (fa *FileAssembler) SetEnhance(enhance bool) {
	fa.ip.SetEnhance(enhance)
}

func (fa *FileAssembler) PutMSDU(msdu *MSDU) {
	firstOrSinglePacket := msdu.Sequence == SequenceFirstSegment || msdu.Sequence == SequenceSingleData

	if firstOrSinglePacket {
		if fa.msduCache[msdu.APID] != nil {
			minfo := fa.msduCache[msdu.APID]
			SLog.Warn("Received first segment to %03x but last data wasn't saved to disk yet! Forcing dump.", msdu.APID)
			_ = minfo.CloseFile()
			ofilename := path.Join(fa.tmpFolder, strconv.FormatInt(int64(msdu.ChannelId), 10), minfo.FileName)
			fa.handleFile(msdu.ChannelId, ofilename)
			fa.msduCache[msdu.APID] = nil
		}

		minfo := MakeMSDUInfo()
		minfo.APID = msdu.APID
		minfo.FileName = fmt.Sprintf("%03x.lrittmp", msdu.APID)
		minfo.LastPacketNumber = msdu.PacketNumber
		if len(msdu.Data) >= 10 {
			head, err := XRIT.MemoryParseFile(msdu.Data[10:])
			if err != nil {
				SLog.Error("Error parsing XRIT Header: %s", err.Error())
				minfo.Header = XRIT.MakeXRITHeader()
			} else {
				minfo.Header = head
			}
		} else {
			minfo.Header = XRIT.MakeXRITHeader()
		}

		fa.msduCache[minfo.APID] = minfo
	} else if msdu.Sequence == SequenceLastSegment || msdu.Sequence == SequenceContinuedSegment {
		if fa.msduCache[msdu.APID] == nil {
			SLog.Debug("Orphan packet for APID %03x!", msdu.APID)
			return
		}
	}

	msduInfo := fa.msduCache[msdu.APID]
	if msduInfo == nil {
		return
	}
	msduInfo.Refresh()

	tmpPath := path.Join(fa.tmpFolder, strconv.FormatInt(int64(msdu.ChannelId), 10))
	fa.ensureDir(tmpPath)

	filename := path.Join(tmpPath, msduInfo.FileName)

	dataToSave := msdu.Data
	if firstOrSinglePacket {
		if len(dataToSave) < 10 {
			return
		}
		dataToSave = dataToSave[10:]
	}

	if msduInfo.writer == nil {
		mode := os.O_WRONLY | os.O_CREATE
		if firstOrSinglePacket {
			mode |= os.O_TRUNC
		} else {
			mode |= os.O_APPEND
		}
		f, err := os.OpenFile(filename, mode, 0644)
		if err != nil {
			SLog.Error("%s", err.Error())
			return
		}
		msduInfo.file = f
		msduInfo.writer = bufio.NewWriterSize(f, fileAssemblerWriteBufSize)
	}

	defer func() {
		if msdu.Sequence == SequenceLastSegment || msdu.Sequence == SequenceSingleData {
			_ = msduInfo.CloseFile()
			fa.handleFile(msdu.ChannelId, filename)
			fa.msduCache[msdu.APID] = nil
		}
	}()

	missedPackets := (msdu.PacketNumber - msduInfo.LastPacketNumber - 1) & 0x3FFF
	if firstOrSinglePacket {
		missedPackets = 0
	}

	if msduInfo.Header != nil && msduInfo.Header.Compression() == PacketData.LRIT_RICE && !firstOrSinglePacket {
		if missedPackets > 0 && msduInfo.Header.ImageStructureHeader != nil {
			SLog.Warn("Missed %d packets on image. Filling with null bytes. Last Packet Number %d and current %d", missedPackets, msduInfo.LastPacketNumber, msdu.PacketNumber)
			fill := make([]byte, msduInfo.Header.ImageStructureHeader.Columns)
			for i := 0; i < missedPackets; i++ {
				if _, err := msduInfo.writer.Write(fill); err != nil {
					SLog.Error("%s", err.Error())
					break
				}
			}
		}

		if msduInfo.Header.RiceCompressionHeader == nil { // Fix bug for GOES-15 TX after GOES-16 Switch. Weird but let's try defaults
			d, err := szwrap.NOAADecompress(dataToSave, 8, 16, int(msduInfo.Header.ImageStructureHeader.Columns), szwrap.SZ_ALLOW_K13_OPTION_MASK|szwrap.SZ_MSB_OPTION_MASK|szwrap.SZ_NN_OPTION_MASK)
			if err != nil {
				SLog.Error("Error decompressing: %s", err.Error())
				return
			}
			dataToSave = d
		} else {
			d, err := szwrap.NOAADecompress(dataToSave, 8, int(msduInfo.Header.RiceCompressionHeader.Pixel), int(msduInfo.Header.ImageStructureHeader.Columns), int(msduInfo.Header.RiceCompressionHeader.Flags))
			if err != nil {
				SLog.Error("Error decompressing: %s", err.Error())
				return
			}
			dataToSave = d
		}
	}

	msduInfo.LastPacketNumber = msdu.PacketNumber

	n, err := msduInfo.writer.Write(dataToSave)
	if err != nil {
		SLog.Error("%s", err.Error())
	}

	if n != len(dataToSave) {
		SLog.Error("Error saving all data. Expected %d bytes saved %d bytes", len(dataToSave), n)
	}
}

func (fa *FileAssembler) handleFile(vcid int, filename string) {
	xh, err := XRIT.ParseFile(filename)
	if err != nil {
		SLog.Error("FileAssembler::handleFile - Error parsing file %s: %s", filename, err)
		_ = os.Remove(filename)
		return
	}

	pathName := fmt.Sprintf("VCID-%d", vcid)
	if n, ok := XRIT.VCID2Name[vcid]; ok {
		pathName = n
	}

	outBase := path.Join(fa.outFolder, pathName)
	fa.ensureDir(outBase)

	SLog.Info("New file (%s): %s", xh.ToNameString(), path.Join(pathName, xh.Filename()))
	newPath := path.Join(outBase, xh.Filename())
	err = os.Rename(filename, newPath)
	if err != nil {
		SLog.Error("Error moving file %s to %s: %s", filename, newPath, err)
		return
	}

	fa.ensureWorkers()
	fa.jobs <- postHandleJob{
		newPath: newPath,
		outBase: outBase,
		vcid:    vcid,
	}
}
