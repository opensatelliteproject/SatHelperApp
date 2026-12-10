package DSP

import (
	"log"

	"github.com/opensatelliteproject/SatHelperApp/DSP/ringbuf"
)

func AddToFifoC64(rb *ringbuf.RingBuffer[complex64], arr []complex64, length int) {
	if length > len(arr) {
		length = len(arr)
	}
	if rb.Write(arr[:length]) < length {
		log.Printf("FIFO Overflowing!!")
	}
}

func AddToFifoS16toC64(rb *ringbuf.RingBuffer[complex64], arr []int16, length int) {
	if ringbuf.WriteS16IQ(rb, arr, length) < length {
		log.Printf("FIFO Overflowing!!")
	}
}

func AddToFifoS8toC64(rb *ringbuf.RingBuffer[complex64], arr []int8, length int) {
	if ringbuf.WriteS8IQ(rb, arr, length) < length {
		log.Printf("FIFO Overflowing!!")
	}
}

func swapAndTrimSlices(a *[]complex64, b *[]complex64, length int) {
	*a = (*a)[:length]
	*b = (*b)[:length]

	c := *b
	*b = *a
	*a = c
}

func checkAndResizeBuffers(length int) {
	if cap(buffer0) < length {
		buffer0 = make([]complex64, length)
	} else {
		buffer0 = buffer0[:length]
	}
	if cap(buffer1) < length {
		buffer1 = make([]complex64, length)
	} else {
		buffer1 = buffer1[:length]
	}
}

func shiftWithConstantSize(arr *[]byte, pos int, length int) {
	copy((*arr)[:length-pos], (*arr)[pos:length])
}
