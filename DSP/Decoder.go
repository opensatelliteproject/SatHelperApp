package DSP

import (
	"bytes"
	"encoding/binary"
	"log"

	. "github.com/logrusorgru/aurora"
	"github.com/opensatelliteproject/SatHelperApp/DSP/ringbuf"
	SLog "github.com/opensatelliteproject/SatHelperApp/Logger"
	"github.com/opensatelliteproject/SatHelperApp/Models"
	"github.com/opensatelliteproject/SatHelperApp/metrics"
	"github.com/racerxdl/segdsp/dsp/fec"
)

const maxViterbiErrors = 500

func InitDecoder() {
	if CurrentConfig.Decoder.UseLastFrameData {
		viterbiData = make([]byte, CodedFrameSize+LastFrameDataBits)
		decodedData = make([]byte, FrameSize+LastFrameData)
		lastFrameEnd = make([]byte, LastFrameDataBits)

		viterbi = fec.NewViterbi27(FrameBits + LastFrameDataBits)

		for i := 0; i < LastFrameDataBits; i++ {
			lastFrameEnd[i] = 0 // int8(0) = soft erasure
		}
	} else {
		viterbiData = make([]byte, CodedFrameSize)
		decodedData = make([]byte, FrameSize)

		viterbi = fec.NewViterbi27(FrameBits)
	}

	codedData = make([]byte, CodedFrameSize)
	rsCorrectedData = make([]byte, FrameSize)
	rsWorkBuffer = make([]byte, 255)

	reedSolomon = fec.NewReedSolomon()
	correlator = fec.NewCorrelator()

	syncWord = make([]byte, 4)

	reedSolomon.SetCopyParityToOutput(true)

	if CurrentConfig.Base.Mode == "lrit" {
		correlator.AddWord(LritUw0)
		correlator.AddWord(LritUw2)
	} else {
		correlator.AddWord(HritUw0)
		correlator.AddWord(HritUw2)
	}

	symbolsFifo = ringbuf.New[byte](FifoSize)

	log.Printf(Cyan("Use Last Frame Data: %t").String(), Bold(Green(CurrentConfig.Decoder.UseLastFrameData)))
}

func decoderLoop() {
	var isCorrupted bool
	lastFrameOk := false

	var localStats Models.Statistics
	var averageRSCorrections float32 = 0.0
	var averageVitCorrections float32 = 0.0
	var lostPacketsPerChannel [256]int64
	var lastPacketCount [256]int64
	var receivedPacketsPerChannel [256]int64
	var flywheelCount = 0
	var derrors [RsBlocks]int32
	var statBuff bytes.Buffer

	for IsRunning() {
		if _, ok := symbolsFifo.ReadExactBlocking(codedData[:CodedFrameSize]); !ok {
			break
		}

		usage := uint32(100 * float32(symbolsFifo.Len()) / float32(FifoSize))
		decodFifoUsage.Store(usage)
		metrics.DecoderFifoUsage(float64(usage))

		if localStats.TotalPackets%AverageLastNSamples == 0 {
			averageRSCorrections = 0
			averageVitCorrections = 0
		}

		if flywheelCount == DefaultFlywheelRecheck {
			lastFrameOk = false
			flywheelCount = 0
		}

		// This reduces CPU Usage
		if !lastFrameOk {
			correlator.Correlate(codedData, CodedFrameSize)
		} else {
			// If we got a good lock before, let's just check if the sync is in correct pos.
			correlator.Correlate(codedData, CodedFrameSize/64)
			if correlator.GetHighestCorrelationPosition() != 0 {
				correlator.Correlate(codedData, CodedFrameSize)
				flywheelCount = 0
			}
		}
		flywheelCount++

		word := correlator.GetCorrelationWordNumber()
		pos := correlator.GetHighestCorrelationPosition()
		corr := correlator.GetHighestCorrelation()
		phaseShift := fec.Phase0
		if word == 1 {
			phaseShift = fec.Phase180
		}

		metrics.SyncCorrelation(int(corr))

		if corr < MinCorrelationBits {
			SLog.Error("Correlation didn't match criteria of %d bits. Got %d", Bold(MinCorrelationBits), Bold(corr))
			lastFrameOk = false
			metrics.SignalStatus(false)
			continue
		}

		if pos != 0 {
			// Sync frame
			shiftWithConstantSize(&codedData, int(pos), CodedFrameSize)
			offset := CodedFrameSize - int(pos)
			if _, ok := symbolsFifo.ReadExactBlocking(codedData[offset:CodedFrameSize]); !ok {
				break
			}
		}

		if CurrentConfig.Base.Mode == "lrit" {
			fec.FixPacket(codedData[:CodedFrameSize], phaseShift, false)
		}

		if CurrentConfig.Decoder.UseLastFrameData {
			copy(viterbiData[:LastFrameDataBits], lastFrameEnd[:LastFrameDataBits])
			copy(viterbiData[LastFrameDataBits:CodedFrameSize+LastFrameDataBits], codedData[:CodedFrameSize])
		} else {
			copy(viterbiData[:CodedFrameSize], codedData[:CodedFrameSize])
		}

		viterbi.Decode(viterbiData, decodedData)

		if CurrentConfig.Base.Mode == "hrit" {
			nrzmDecodeSize := FrameSize
			if CurrentConfig.Decoder.UseLastFrameData {
				nrzmDecodeSize += LastFrameData
			}

			fec.NRZMDecode(decodedData[:nrzmDecodeSize])
		}

		vitBitErr := viterbi.GetBER()
		vitBitErr -= LastFrameDataBits / 2

		if vitBitErr < 0 { // Dont account for last frame data bit errors
			vitBitErr = 0
		}

		metrics.Viterbi(vitBitErr)

		signalQuality := 100 * ((float32(maxViterbiErrors) - float32(vitBitErr)) / float32(maxViterbiErrors))
		if signalQuality > 100 {
			signalQuality = 100
		} else if signalQuality < 0 {
			signalQuality = 0
		}

		metrics.SignalQuality(int(signalQuality))

		averageVitCorrections += float32(vitBitErr)

		if CurrentConfig.Decoder.UseLastFrameData {
			shiftWithConstantSize(&decodedData, LastFrameData/2, FrameSize+LastFrameData/2)
			copy(lastFrameEnd[:LastFrameDataBits], viterbiData[CodedFrameSize:CodedFrameSize+LastFrameDataBits])
		}

		copy(syncWord[:SyncWordSize], decodedData[:SyncWordSize])
		copy(localStats.SyncWord[:SyncWordSize], decodedData[:SyncWordSize])

		shiftWithConstantSize(&decodedData, SyncWordSize, FrameSize-SyncWordSize)

		localStats.AverageVitCorrections += uint16(vitBitErr)
		localStats.TotalPackets += 1

		fec.DeRandomize(decodedData[:FrameSize-SyncWordSize])

		totalBytesFixed := int32(0)

		for i := 0; i < RsBlocks; i++ {
			reedSolomon.Deinterleave(decodedData, rsWorkBuffer, i, RsBlocks)
			derrors[i] = int32(reedSolomon.DecodeCCSDS(rsWorkBuffer))
			reedSolomon.Interleave(rsWorkBuffer, rsCorrectedData, i, RsBlocks)
			if derrors[i] != -1 {
				averageRSCorrections += float32(derrors[i])
			}
			localStats.RsErrors[i] = derrors[i]
			if derrors[i] > -1 {
				totalBytesFixed += derrors[i]
			}
		}

		metrics.ReedSolomon(int(totalBytesFixed))

		if derrors[0] == -1 && derrors[1] == -1 && derrors[2] == -1 && derrors[3] == -1 {
			isCorrupted = true
			lastFrameOk = false
			localStats.DroppedPackets += 1
			metrics.SignalStatus(false)
		} else {
			isCorrupted = false
			lastFrameOk = true
			metrics.SignalStatus(true)
		}

		scid := ((rsCorrectedData[0] & 0x3F) << 2) | (rsCorrectedData[1]&0xC0)>>6
		vcid := rsCorrectedData[1] & 0x3F
		counter := (uint64(rsCorrectedData[2]) << 16) | (uint64(rsCorrectedData[3]) << 8) | uint64(rsCorrectedData[4])

		localStats.StartTime = startTime
		localStats.DecoderFifoUsage = GetDecoderFIFOUsage()
		localStats.DemodulatorFifoUsage = GetDemodFIFOUsage()
		localStats.SCID = scid
		localStats.VCID = vcid
		localStats.PacketNumber = counter
		localStats.VitErrors = uint16(vitBitErr)
		localStats.FrameBits = FrameBits
		localStats.SignalQuality = uint8(signalQuality)
		localStats.SyncCorrelation = uint8(corr)
		localStats.PhaseCorrection = uint8(phaseShift)

		if !isCorrupted {
			if lastPacketCount[vcid]+1 != int64(counter) && lastPacketCount[vcid] > -1 {
				lostCount := int(int64(counter) - lastPacketCount[vcid] - 1)
				localStats.LostPackets += uint64(lostCount)
				lostPacketsPerChannel[vcid] += int64(lostCount)
			}
			lastPacketCount[vcid] = int64(counter)
			if receivedPacketsPerChannel[vcid] == -1 {
				receivedPacketsPerChannel[vcid] = 1
			} else {
				receivedPacketsPerChannel[vcid] = receivedPacketsPerChannel[vcid] + 1
			}

			if localStats.TotalPackets%AverageLastNSamples == 0 {
				localStats.AverageRSCorrections = uint8(averageRSCorrections / 4)
				localStats.AverageVitCorrections = uint16(averageVitCorrections)
			} else {
				localStats.AverageRSCorrections = uint8(averageRSCorrections / float32(4*(localStats.TotalPackets%AverageLastNSamples)))
				localStats.AverageVitCorrections = uint16(averageVitCorrections / float32(localStats.TotalPackets%AverageLastNSamples))
			}
			localStats.FrameLock = 1
			localStats.ReceivedPacketsPerChannel = receivedPacketsPerChannel
			localStats.LostPacketsPerChannel = lostPacketsPerChannel
			if SDemuxer != nil {
				SDemuxer.SendData(rsCorrectedData[:FrameSize-RsParityBlockSize-SyncWordSize])
			}
		} else {
			localStats.FrameLock = 0
		}

		SetStats(localStats)

		if StatisticsServer != nil {
			statBuff.Reset()
			err := binary.Write(&statBuff, binary.LittleEndian, localStats)
			if err != nil {
				SLog.Error("Error parsing statistics: %s", err)
			} else {
				StatisticsServer.SendData(statBuff.Bytes())
			}
		}
	}
}
