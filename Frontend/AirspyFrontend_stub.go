//go:build !airspy

package Frontend

func AirspyInitialize()   {}
func AirspyDeinitialize() {}

func NewAirspyFrontend() BaseFrontend {
	return &unsupportedFrontend{name: "Airspy", tag: "airspy"}
}
