package Frontend

import (
	"github.com/opensatelliteproject/SatHelperApp/Logger"
	"unsafe"
)

const SampleTypeFloatIQ = 0
const SampleTypeS16IQ = 1
const SampleTypeS8IQ = 2

type SampleCallbackData struct {
	ComplexArray []complex64
	Int16Array   []int16
	Int8Array    []int8
	SampleType   int
	NumSamples   int
}

type SamplesCallback func(data SampleCallbackData)

type GoCallback struct {
	callback SamplesCallback
}

func NewGoCallback() GoCallback {
	return GoCallback{}
}

func (p *GoCallback) Info(str string) {
	SLog.Info("%s", str)
}

func (p *GoCallback) Error(str string) {
	SLog.Error("%s", str)
}

func (p *GoCallback) Warn(str string) {
	SLog.Warn("%s", str)
}

func (p *GoCallback) Debug(str string) {
	SLog.Debug("%s", str)
}

// cPtr converts a C-allocated address received as uintptr from a SWIG callback
// into an unsafe.Pointer. Safe because the memory is owned by the C SDR driver,
// not the Go garbage collector.
func cPtr(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}

func (p *GoCallback) CbFloatIQ(data uintptr, length int) {
	if length <= 0 || p.callback == nil {
		return
	}
	arr := unsafe.Slice((*complex64)(cPtr(data)), length)
	p.callback(SampleCallbackData{
		ComplexArray: arr,
		NumSamples:   length,
		SampleType:   SampleTypeFloatIQ,
	})
}

func (p *GoCallback) CbS16IQ(data uintptr, length int) {
	if length <= 0 || p.callback == nil {
		return
	}
	// Length times two, because each sample contains an I and a Q in S16
	arr := unsafe.Slice((*int16)(cPtr(data)), length*2)
	p.callback(SampleCallbackData{
		Int16Array: arr,
		NumSamples: length,
		SampleType: SampleTypeS16IQ,
	})
}

func (p *GoCallback) CbS8IQ(data uintptr, length int) {
	if length <= 0 || p.callback == nil {
		return
	}
	// Length times two, because each sample contains an I and a Q in S8
	arr := unsafe.Slice((*int8)(cPtr(data)), length*2)
	p.callback(SampleCallbackData{
		Int8Array:  arr,
		NumSamples: length,
		SampleType: SampleTypeS8IQ,
	})
}

type BaseFrontend interface {
	SetSampleRate(sampleRate uint32) uint32
	SetCenterFrequency(centerFrequency uint32) uint32
	GetAvailableSampleRates() []uint32
	Start()
	Stop()
	SetAntenna(value string)
	SetAGC(agc bool)
	SetGain1(value uint8)
	SetGain2(value uint8)
	SetGain3(value uint8)
	SetBiasT(value bool)
	GetCenterFrequency() uint32
	GetName() string
	GetShortName() string
	GetSampleRate() uint32
	SetSamplesAvailableCallback(cb SamplesCallback)
	Init() bool
	Destroy()
}
