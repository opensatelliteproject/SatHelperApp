package ImageData

import (
	"embed"
	"path"
)

//go:embed files/*
var embeddedFiles embed.FS

// Asset returns the embedded asset bytes by filename (relative to files/).
func Asset(name string) ([]byte, error) {
	return embeddedFiles.ReadFile(path.Join("files", name))
}

// MustAsset returns the embedded asset bytes or panics if not found.
func MustAsset(name string) []byte {
	data, err := Asset(name)
	if err != nil {
		panic("asset: Asset(" + name + "): " + err.Error())
	}
	return data
}
