package Frontend

import SLog "github.com/opensatelliteproject/SatHelperApp/Logger"

type unsupportedFrontend struct {
	name string
	tag  string
}

func (u *unsupportedFrontend) SetSampleRate(uint32) uint32         { return 0 }
func (u *unsupportedFrontend) SetCenterFrequency(uint32) uint32    { return 0 }
func (u *unsupportedFrontend) GetAvailableSampleRates() []uint32   { return nil }
func (u *unsupportedFrontend) Start()                              {}
func (u *unsupportedFrontend) Stop()                               {}
func (u *unsupportedFrontend) SetAntenna(string)                   {}
func (u *unsupportedFrontend) SetAGC(bool)                         {}
func (u *unsupportedFrontend) SetGain1(uint8)                      {}
func (u *unsupportedFrontend) SetGain2(uint8)                      {}
func (u *unsupportedFrontend) SetGain3(uint8)                      {}
func (u *unsupportedFrontend) SetBiasT(bool)                       {}
func (u *unsupportedFrontend) GetCenterFrequency() uint32          { return 0 }
func (u *unsupportedFrontend) GetName() string                     { return u.name + " (not compiled)" }
func (u *unsupportedFrontend) GetShortName() string                { return u.name }
func (u *unsupportedFrontend) GetSampleRate() uint32               { return 0 }
func (u *unsupportedFrontend) SetSamplesAvailableCallback(SamplesCallback) {}
func (u *unsupportedFrontend) Destroy()                            {}
func (u *unsupportedFrontend) Init() bool {
	SLog.Error("%s frontend support is not compiled into this binary. Rebuild with -tags %s", u.name, u.tag)
	return false
}
