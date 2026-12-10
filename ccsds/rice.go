package ccsds

import (
	"fmt"
	"math"
)

// CCSDS 121.0-B-2 / libaec (SZ) option masks used by NOAA LRIT/HRIT Rice compression.
const (
	RiceAllowK13Mask = 1   // SZ_ALLOW_K13_OPTION_MASK
	RiceChipMask     = 2   // SZ_CHIP_OPTION_MASK
	RiceECMask       = 4   // SZ_EC_OPTION_MASK
	RiceLSBMask      = 8   // SZ_LSB_OPTION_MASK
	RiceMSBMask      = 16  // SZ_MSB_OPTION_MASK
	RiceNNMask       = 32  // SZ_NN_OPTION_MASK
	RiceRawMask      = 128 // SZ_RAW_OPTION_MASK
)

type bitReader struct {
	data   []byte
	bitPos int
	bitLen int
}

func newBitReader(data []byte) *bitReader {
	return &bitReader{
		data:   data,
		bitLen: len(data) * 8,
	}
}

func (br *bitReader) readBits(n int) (uint32, error) {
	if n == 0 {
		return 0, nil
	}
	if br.bitPos+n > br.bitLen {
		return 0, fmt.Errorf("rice: unexpected EOF reading %d bits at bit %d/%d", n, br.bitPos, br.bitLen)
	}
	var val uint32
	rem := n
	for rem > 0 {
		byteIdx := br.bitPos >> 3
		bitOff := br.bitPos & 7
		avail := 8 - bitOff
		take := rem
		if take > avail {
			take = avail
		}
		shift := avail - take
		mask := byte((1 << uint(take)) - 1)
		bits := (br.data[byteIdx] >> uint(shift)) & mask
		val = (val << uint(take)) | uint32(bits)
		br.bitPos += take
		rem -= take
	}
	return val, nil
}

// readFS reads a Fundamental Sequence codeword (count of leading 0 bits terminated by a 1 bit).
func (br *bitReader) readFS() (uint32, error) {
	var zeros uint32
	for {
		if br.bitPos >= br.bitLen {
			return 0, fmt.Errorf("rice: unexpected EOF in FS codeword at bit %d", br.bitPos)
		}
		b := br.data[br.bitPos>>3]
		bitOff := br.bitPos & 7
		if (b & (1 << uint(7-bitOff))) != 0 {
			br.bitPos++
			return zeros, nil
		}
		zeros++
		br.bitPos++
	}
}

// NOAARiceDecompress decodes a CCSDS 121.0-B-2 / NOAA LRIT Rice-compressed scanline.
// Supports 8-bit and 16-bit unsigned samples with MSB-first bitstream and optional
// Nearest-Neighbor (NN) preprocessor, matching libaec/szwrap.NOAADecompress.
func NOAARiceDecompress(input []byte, bitsPerPixel, pixelsPerBlock, pixelsPerScanline, mask int) ([]byte, error) {
	if bitsPerPixel <= 0 || bitsPerPixel > 16 {
		return nil, fmt.Errorf("rice: unsupported bitsPerPixel %d", bitsPerPixel)
	}
	if pixelsPerBlock <= 0 {
		return nil, fmt.Errorf("rice: invalid pixelsPerBlock %d", pixelsPerBlock)
	}
	if pixelsPerScanline <= 0 {
		return nil, nil
	}

	bytesPerPixel := 1
	if bitsPerPixel > 8 {
		bytesPerPixel = 2
	}
	output := make([]byte, pixelsPerScanline*bytesPerPixel)
	if len(input) == 0 {
		return output, nil
	}

	idBits := 3
	if bitsPerPixel > 8 {
		idBits = 4
	}
	uncompID := uint32((1 << uint(idBits)) - 1)
	useNN := (mask & RiceNNMask) != 0
	xmax := uint32((1 << uint(bitsPerPixel)) - 1)

	br := newBitReader(input)
	samples := make([]uint32, pixelsPerScanline)
	deltas := make([]uint32, pixelsPerBlock)

	totalBlocks := (pixelsPerScanline + pixelsPerBlock - 1) / pixelsPerBlock
	// In NOAA RAW mode, RSI is the whole scanline (first block is the reference block).
	outIdx := 0
	blockIdx := 0
	var prev uint32

	for blockIdx < totalBlocks && outIdx < pixelsPerScanline {
		isRef := useNN && blockIdx == 0
		blockLen := pixelsPerBlock
		if outIdx+blockLen > pixelsPerScanline {
			blockLen = pixelsPerScanline - outIdx
		}

		id, err := br.readBits(idBits)
		if err != nil {
			return output, err
		}

		if id == 0 {
			// Low-entropy option: 0 = zero-block, 1 = second-extension
			extBit, err := br.readBits(1)
			if err != nil {
				return output, err
			}
			if extBit == 0 {
				// Zero-block option
				if isRef {
					ref, err := br.readBits(bitsPerPixel)
					if err != nil {
						return output, err
					}
					prev = ref
				}
				rosCode, err := br.readFS()
				if err != nil {
					return output, err
				}
				var zeroBlocks int
				if rosCode == 4 {
					// ROS code 4 means remainder of the reference segment (up to next 64-block boundary / end of RSI).
					remBlocks := totalBlocks - blockIdx
					// CCSDS 121.0-B-2 Table 5-2: ROS=4 fills up to next 64-block segment boundary (or end of RSI).
					toSegEnd := 64 - (blockIdx % 64)
					if remBlocks < toSegEnd {
						zeroBlocks = remBlocks
					} else {
						zeroBlocks = toSegEnd
					}
				} else if rosCode < 4 {
					zeroBlocks = int(rosCode) + 1
				} else {
					zeroBlocks = int(rosCode)
				}

				for zb := 0; zb < zeroBlocks && blockIdx < totalBlocks && outIdx < pixelsPerScanline; zb++ {
					n := pixelsPerBlock
					if outIdx+n > pixelsPerScanline {
						n = pixelsPerScanline - outIdx
					}
					for i := 0; i < n; i++ {
						if useNN {
							samples[outIdx] = prev
						} else {
							samples[outIdx] = 0
						}
						outIdx++
					}
					blockIdx++
				}
				continue
			}

			// Second-extension option (extBit == 1)
			numDeltas := blockLen
			if isRef {
				ref, err := br.readBits(bitsPerPixel)
				if err != nil {
					return output, err
				}
				samples[outIdx] = ref
				prev = ref
				outIdx++
				numDeltas--
			}

			// Pairs of mapped deltas; if reference block (odd count), first pair has implicit leading 0.
			di := 0
			if isRef {
				ms, err := br.readFS()
				if err != nil {
					return output, err
				}
				_, d1 := decodeSecondExtPair(ms)
				if di < numDeltas {
					deltas[di] = d1
					di++
				}
			}
			for di < numDeltas {
				ms, err := br.readFS()
				if err != nil {
					return output, err
				}
				d0, d1 := decodeSecondExtPair(ms)
				deltas[di] = d0
				di++
				if di < numDeltas {
					deltas[di] = d1
					di++
				}
			}
			for i := 0; i < numDeltas; i++ {
				if useNN {
					prev = unmapNN(prev, deltas[i], xmax)
					samples[outIdx] = prev
				} else {
					samples[outIdx] = deltas[i]
				}
				outIdx++
			}
			blockIdx++
			continue
		}

		if id == uncompID {
			// Uncompressed block: ref (if reference block) + raw bitsPerPixel mapped deltas
			numDeltas := blockLen
			if isRef {
				ref, err := br.readBits(bitsPerPixel)
				if err != nil {
					return output, err
				}
				samples[outIdx] = ref
				prev = ref
				outIdx++
				numDeltas--
			}
			for i := 0; i < numDeltas; i++ {
				d, err := br.readBits(bitsPerPixel)
				if err != nil {
					return output, err
				}
				if useNN {
					prev = unmapNN(prev, d, xmax)
					samples[outIdx] = prev
				} else {
					samples[outIdx] = d
				}
				outIdx++
			}
			blockIdx++
			continue
		}

		// Split-sample option: k = id - 1
		k := int(id - 1)
		numDeltas := blockLen
		if isRef {
			ref, err := br.readBits(bitsPerPixel)
			if err != nil {
				return output, err
			}
			samples[outIdx] = ref
			prev = ref
			outIdx++
			numDeltas--
		}

		// Read FS quotients first, then k-bit remainders.
		for i := 0; i < numDeltas; i++ {
			q, err := br.readFS()
			if err != nil {
				return output, err
			}
			deltas[i] = q << uint(k)
		}
		if k > 0 {
			for i := 0; i < numDeltas; i++ {
				r, err := br.readBits(k)
				if err != nil {
					return output, err
				}
				deltas[i] |= r
			}
		}

		for i := 0; i < numDeltas; i++ {
			if useNN {
				prev = unmapNN(prev, deltas[i], xmax)
				samples[outIdx] = prev
			} else {
				samples[outIdx] = deltas[i]
			}
			outIdx++
		}
		blockIdx++
	}

	if bytesPerPixel == 1 {
		for i, s := range samples {
			output[i] = byte(s)
		}
	} else {
		for i, s := range samples {
			output[i*2] = byte(s >> 8)
			output[i*2+1] = byte(s)
		}
	}
	return output, nil
}

// decodeSecondExtPair inverts m_s = (d0+d1)*(d0+d1+1)/2 + d1.
func decodeSecondExtPair(ms uint32) (uint32, uint32) {
	// gamma = floor((sqrt(8*ms + 1) - 1) / 2)
	gamma := uint32((math.Sqrt(float64(8*ms+1)) - 1.0) / 2.0)
	for (gamma+1)*(gamma+2)/2 <= ms {
		gamma++
	}
	for gamma*(gamma+1)/2 > ms {
		gamma--
	}
	d1 := ms - gamma*(gamma+1)/2
	d0 := gamma - d1
	return d0, d1
}

// unmapNN inverts CCSDS 121.0-B-2 nearest-neighbor prediction mapping.
func unmapNN(prev, d, xmax uint32) uint32 {
	theta := prev
	if xmax-prev < theta {
		theta = xmax - prev
	}
	if d <= 2*theta {
		if d&1 == 0 {
			return prev + (d >> 1)
		}
		return prev - ((d + 1) >> 1)
	}
	if theta == prev {
		return d
	}
	return xmax - d
}
