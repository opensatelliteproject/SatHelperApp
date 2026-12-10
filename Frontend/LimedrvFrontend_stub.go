//go:build !limesdr

package Frontend

func NewLimeDrvFrontend() BaseFrontend {
	return &unsupportedFrontend{name: "LimeSDR", tag: "limesdr"}
}
