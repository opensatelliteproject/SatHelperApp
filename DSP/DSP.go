package DSP

import (
	"math"
	"time"

	. "github.com/logrusorgru/aurora"
	"github.com/opensatelliteproject/SatHelperApp/DSP/ringbuf"
	"github.com/opensatelliteproject/SatHelperApp/Frontend"
	SLog "github.com/opensatelliteproject/SatHelperApp/Logger"
	"github.com/opensatelliteproject/SatHelperApp/metrics"
	"github.com/racerxdl/segdsp/dsp"
	"github.com/racerxdl/segdsp/dsp/digital"
)

func InitAll() {
	InitDSP()
	InitDecoder()
}

const (
	defaultTransitionWidth = 200e3
	minProcessBlock        = 64 * 1024
	maxProcessBlock        = 256 * 1024
)

var circuitSampleRate float32

func InitDSP() {
	Device.SetSamplesAvailableCallback(newSamplesCallback)
	lastConstellationSend = time.Now()
	samplesFifo = ringbuf.New[complex64](FifoSize)
	constellationFifo = ringbuf.New[byte](2048)
	constellationBuffer = make([]byte, 1024)
	buffer0 = make([]complex64, maxProcessBlock)
	buffer1 = make([]complex64, maxProcessBlock)
	symbolsScratch = make([]byte, 0, maxProcessBlock)
	constellationScratch = make([]byte, 0, 2048)

	circuitSampleRate = float32(Device.GetSampleRate()) / float32(CurrentConfig.Base.Decimation)
	sps := circuitSampleRate / float32(CurrentConfig.Base.SymbolRate)

	SLog.Debug("Samples per Symbol: %f", Bold(Green(sps)))
	SLog.Debug("Circuit Sample Rate: %f", Bold(Green(circuitSampleRate)))
	SLog.Debug("Low Pass Decimator Cut Frequency: %f", Bold(Green(circuitSampleRate/2)))

	SLog.Debug("Center Frequency: %d MHz", Bold(Green(Device.GetCenterFrequency())))
	SLog.Debug("Automatic Gain Control: %t", Bold(Green(CurrentConfig.Base.AGCEnabled)))

	// region SegDSP
	agc = dsp.MakeSimpleAGC(AgcRate, AgcReference, AgcGain, AgcMaxGain)
	rrcFilter = dsp.MakeFirFilter(dsp.MakeRRC(1, float64(circuitSampleRate), float64(CurrentConfig.Base.SymbolRate), float64(CurrentConfig.Base.RRCAlpha), RrcTaps))

	newDecimatorTaps := dsp.MakeLowPass(1, float64(Device.GetSampleRate()), float64(circuitSampleRate/2)-defaultTransitionWidth/2, defaultTransitionWidth)
	decimator = dsp.MakeDecimationFirFilter(int(CurrentConfig.Base.Decimation), newDecimatorTaps)

	costasLoop = dsp.MakeCostasLoop2(PllAlpha)
	clockRecovery = digital.NewComplexClockRecovery(sps, ClockGainOmega, ClockMu, ClockAlpha, ClockOmegaLimit)
	// endregion
}

func newSamplesCallback(d Frontend.SampleCallbackData) {
	switch d.SampleType {
	case Frontend.SampleTypeFloatIQ:
		AddToFifoC64(samplesFifo, d.ComplexArray, d.NumSamples)
	case Frontend.SampleTypeS16IQ:
		AddToFifoS16toC64(samplesFifo, d.Int16Array, d.NumSamples)
	case Frontend.SampleTypeS8IQ:
		AddToFifoS8toC64(samplesFifo, d.Int8Array, d.NumSamples)
	}
}

func sendConstellation() {
	if ConstellationServer != nil && constellationFifo.Len() >= 1024 && time.Since(lastConstellationSend) > (time.Millisecond*10) {
		if constellationFifo.Read(constellationBuffer) == 1024 {
			ConstellationServer.SendData(constellationBuffer)
			lastConstellationSend = time.Now()
		}
	}
}

func GetCostasFrequency() float32 {
	return math.Float32frombits(costasFreqBits.Load())
}

func processSamples() bool {
	usage := uint32(100 * float32(samplesFifo.Len()) / float32(FifoSize))
	demodFifoUsage.Store(usage)
	metrics.DemodulatorFifoUsage(float64(usage))

	checkAndResizeBuffers(maxProcessBlock)
	length, ok := samplesFifo.ReadAtLeastBlocking(minProcessBlock, buffer0[:maxProcessBlock])
	if !ok || length == 0 {
		return false
	}

	ban := buffer0[:length]
	bbn := buffer1[:length]

	if CurrentConfig.Base.Decimation > 1 {
		length = decimator.WorkBuffer(ban, bbn)
		swapAndTrimSlices(&ban, &bbn, length)
	}

	length = agc.WorkBuffer(ban, bbn)
	swapAndTrimSlices(&ban, &bbn, length)

	length = rrcFilter.WorkBuffer(ban, bbn)
	swapAndTrimSlices(&ban, &bbn, length)

	length = costasLoop.WorkBuffer(ban, bbn)
	costasFreqBits.Store(math.Float32bits(costasLoop.GetFrequencyHz(circuitSampleRate)))
	swapAndTrimSlices(&ban, &bbn, length)

	symbols := clockRecovery.WorkBuffer(ban, bbn)
	swapAndTrimSlices(&ban, &bbn, symbols)

	outSlice := ban[:symbols]

	if cap(symbolsScratch) < symbols {
		symbolsScratch = make([]byte, symbols)
	} else {
		symbolsScratch = symbolsScratch[:symbols]
	}

	sendConst := CurrentConfig.Base.SendConstellation
	if sendConst {
		constellationScratch = constellationScratch[:0]
	}

	for i := 0; i < symbols; i++ {
		z := outSlice[i]
		v := real(z) * 127
		if v > 127 {
			v = 127
		} else if v < -128 {
			v = -128
		}
		symbolsScratch[i] = byte(int8(v))

		if sendConst {
			v2 := imag(z) * 127
			if v2 > 127 {
				v2 = 127
			} else if v2 < -128 {
				v2 = -128
			}
			constellationScratch = append(constellationScratch, byte(int8(v2)), byte(int8(v)))
		}
	}

	symbolsFifo.Write(symbolsScratch)
	if sendConst {
		constellationFifo.WriteOverwrite(constellationScratch)
		sendConstellation()
	}

	return true
}

func GetDemodFIFOUsage() uint8 {
	return uint8(demodFifoUsage.Load())
}

func GetDecoderFIFOUsage() uint8 {
	return uint8(decodFifoUsage.Load())
}

func SetRunning(r bool) {
	running.Store(r)
	if !r {
		if samplesFifo != nil {
			samplesFifo.Close()
		}
		if symbolsFifo != nil {
			symbolsFifo.Close()
		}
		if constellationFifo != nil {
			constellationFifo.Close()
		}
	}
}

func IsRunning() bool {
	return running.Load()
}

func symbolProcessLoop() {
	SLog.Info("Symbol Process Routine started")

	for IsRunning() {
		if !processSamples() {
			break
		}
	}

	SLog.Error("Symbol Process Routine stopped")
}

func StartDSPLoops() {
	startTime = uint32(time.Now().Unix() & 0xFFFFFFFF)
	go symbolProcessLoop()
	go decoderLoop()
}
