//go:build !rtlsdr

package Frontend

func NewRTLSDRFrontend() BaseFrontend {
	return &unsupportedFrontend{name: "RTLSDR", tag: "rtlsdr"}
}
