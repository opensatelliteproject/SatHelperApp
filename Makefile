MODULE := github.com/opensatelliteproject/SatHelperApp
REV_VAR := $(MODULE).RevString
VERSION_VAR := $(MODULE).VersionString
BUILD_DATE_VAR := $(MODULE).CompilationDate
BUILD_TIME_VAR := $(MODULE).CompilationTime

REPO_VERSION := $(shell git describe --always --dirty --tags 2>/dev/null || echo dev)
REPO_REV := $(shell git rev-parse HEAD 2>/dev/null || echo unknown)
BUILD_DATE := $(shell date +"%b %d %Y")
BUILD_TIME := $(shell date +"%H:%M:%S")

GO ?= go
DESTDIR ?= /usr/local/bin
INTSIZE := $(shell getconf LONG_BIT)
SDR_TAGS ?= airspy rtlsdr limesdr

LDFLAGS := -ldflags "-X $(REV_VAR)=$(REPO_REV) -X $(VERSION_VAR)=$(REPO_VERSION) -X '$(BUILD_DATE_VAR)=$(BUILD_DATE)' -X $(BUILD_TIME_VAR)=$(BUILD_TIME)"

ALL_BINS := SatHelperApp DemuxReplay xritparse xritcat xritimg xritpdcs SatHelperDump SatHelperClient

.PHONY: all build build-sdr build-tools swig test bench lint install clean

all: build

swig:
	swig -cgo -go -c++ -intgosize $(INTSIZE) Frontend/AirspyDevice/AirspyDevice.i
	swig -cgo -go -c++ -intgosize $(INTSIZE) Frontend/RTLSDRDevice/RTLSDRDevice.i

build-tools:
	$(GO) build $(LDFLAGS) -o xritparse ./cmd/xritparse
	$(GO) build $(LDFLAGS) -o xritcat ./cmd/xritcat
	$(GO) build $(LDFLAGS) -o xritimg ./cmd/xritimg
	$(GO) build $(LDFLAGS) -o xritpdcs ./cmd/xritpdcs
	$(GO) build $(LDFLAGS) -o SatHelperDump ./cmd/MultiSegmentDump
	$(GO) build $(LDFLAGS) -o SatHelperClient ./cmd/rpcClient

build: build-tools
	$(GO) build $(LDFLAGS) -o SatHelperApp ./cmd/SatHelperApp
	$(GO) build $(LDFLAGS) -o DemuxReplay ./cmd/demuxReplay

build-sdr: build-tools
	$(GO) build -tags "$(SDR_TAGS)" $(LDFLAGS) -o SatHelperApp ./cmd/SatHelperApp
	$(GO) build $(LDFLAGS) -o DemuxReplay ./cmd/demuxReplay

install:
	install -d $(DESTDIR)
	for bin in $(ALL_BINS); do \
		if [ -f "$$bin" ]; then install -m 0755 "$$bin" "$(DESTDIR)/$$bin"; fi; \
	done

test:
	$(GO) test -v -race $(shell $(GO) list ./... | grep -v '/Frontend/AirspyDevice' | grep -v '/Frontend/RTLSDRDevice')

bench:
	$(GO) test -run=^$$ -bench=. -benchmem ./ImageProcessor/... ./DSP/ringbuf/... ./ccsds/...

lint:
	golangci-lint run

clean:
	rm -f $(ALL_BINS)
	rm -rf .gopath
