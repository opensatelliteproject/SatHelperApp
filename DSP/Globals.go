package DSP

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/opensatelliteproject/SatHelperApp/DSP/ringbuf"
	"github.com/opensatelliteproject/SatHelperApp/Demuxer"
	"github.com/opensatelliteproject/SatHelperApp/Frontend"
	"github.com/opensatelliteproject/SatHelperApp/Models"
	"github.com/racerxdl/segdsp/dsp"
	"github.com/racerxdl/segdsp/dsp/digital"
	"github.com/racerxdl/segdsp/dsp/fec"
)

// region Global Globals
var running atomic.Bool

// endregion
// region DSP Globals
var samplesFifo *ringbuf.RingBuffer[complex64]
var buffer0 []complex64
var buffer1 []complex64
var symbolsScratch []byte
var constellationScratch []byte

var Device Frontend.BaseFrontend

// region SegDSP Blocks
var agc *dsp.SimpleAGC
var rrcFilter *dsp.FirFilter
var decimator *dsp.FirFilter
var costasLoop dsp.CostasLoop
var clockRecovery *digital.ComplexClockRecovery

// endregion

// endregion
// region Decoder Globals
var symbolsFifo *ringbuf.RingBuffer[byte]
var constellationFifo *ringbuf.RingBuffer[byte]

var viterbiData []byte
var decodedData []byte
var lastFrameEnd []byte

var codedData []byte
var rsCorrectedData []byte
var rsWorkBuffer []byte

var syncWord []byte

var viterbi *fec.Viterbi27
var reedSolomon *fec.ReedSolomon
var correlator *fec.Correlator

var statistics Models.Statistics
var statisticsMutex = &sync.Mutex{}

var ConstellationServer *Demuxer.UDPServer

var SDemuxer Demuxer.BaseDemuxer
var StatisticsServer *Demuxer.TCPServer

var demodFifoUsage atomic.Uint32
var decodFifoUsage atomic.Uint32
var costasFreqBits atomic.Uint32

var lastConstellationSend time.Time
var constellationBuffer []byte

var startTime uint32

// endregion

func GetStats() Models.Statistics {
	statisticsMutex.Lock()
	stat := statistics
	statisticsMutex.Unlock()
	return stat
}

func SetStats(stat Models.Statistics) {
	statisticsMutex.Lock()
	statistics = stat
	statisticsMutex.Unlock()
}
