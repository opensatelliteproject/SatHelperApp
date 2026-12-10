[![SatHelperApp](https://snapcraft.io/sathelperapp/badge.svg)](https://snapcraft.io/sathelperapp) [![CI](https://github.com/opensatelliteproject/SatHelperApp/actions/workflows/ci.yml/badge.svg)](https://github.com/opensatelliteproject/SatHelperApp/actions/workflows/ci.yml) [![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

# SatHelperApp

The OpenSatelliteProject Satellite Helper Application — a GOES LRIT/HRIT demodulator, CCSDS/XRIT decoder, image processor, and CLI toolkit written in Go (powered by [SegDSP](https://github.com/racerxdl/segdsp)).

By default, SatHelperApp and all companion tools compile as pure Go (`CGO_ENABLED=0`) with no external C libraries required (supporting `cfile` and `spyserver` frontends, CCSDS Rice decompression, and XRIT image processing). Native SDR hardware drivers (`airspy`, `rtlsdr`, `limesdr`) are enabled via optional Go build tags.

## Building

### Pure Go (no C dependencies)

Requires Go 1.26+ (or Go 1.24+):

```bash
make build
```

This builds all binaries in the repository root: `SatHelperApp`, `DemuxReplay`, `xritparse`, `xritcat`, `xritimg`, `xritpdcs`, `SatHelperDump`, and `SatHelperClient`.

### With Hardware SDR Frontends

Install the C development libraries for the devices you need (`libairspy-dev`, `librtlsdr-dev`, `liblimesuite-dev`, `libusb-1.0-0-dev`), then build with the corresponding build tags:

```bash
# Enable all hardware SDR frontends
make build-sdr

# Or select specific frontends
go build -tags "airspy rtlsdr" ./cmd/SatHelperApp
```

### Nix

```bash
# Pure-Go build (all binaries)
nix build

# Build with Airspy, RTL-SDR, and LimeSDR support
nix build .#sathelperapp-sdr

# Run directly
nix run

# Development shells
nix develop        # Go, golangci-lint, protoc
nix develop .#sdr  # Adds airspy, rtl-sdr, limesuite, swig
```

## Usage

Run `SatHelperApp`:

```bash
./SatHelperApp
```

On first run, it creates `$HOME/SatHelperApp/SatHelperApp.cfg` with default settings (override with `-config /path/to/file.cfg` and `-logdir /path/to/logs`). Set `Display = false` under `[Decoder]` for headless/systemd operation.

Run tests and benchmarks:

```bash
make test
make bench
```

## Thanks

Thanks to everyone who helped with the project:

- [@hdoverobinson](https://github.com/hdoverobinson)
- [@usa_satcom](https://twitter.com/usa_satcom)
- [@devnulling](https://twitter.com/devnulling/)
- [@luigifreitas](https://github.com/luigifreitas)
- [@Gonzih](https://github.com/Gonzih)

Thanks also to the companies that provided hardware for testing OpenSatelliteProject:

- [LimeMicro](https://limemicro.com/)
- [SDRPlay](https://www.sdrplay.com/)
- [Airspy](https://airspy.com/)
