package ringbuf

import (
	"sync"
)

// RingBuffer is a fixed-capacity, thread-safe, zero-allocation typed circular buffer
// with condition-variable signaling to avoid busy-polling.
type RingBuffer[T any] struct {
	mu     sync.Mutex
	cond   *sync.Cond
	buf    []T
	head   int
	tail   int
	count  int
	closed bool
}

// New creates a RingBuffer with the given capacity.
func New[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		panic("ringbuf: capacity must be positive")
	}
	rb := &RingBuffer[T]{
		buf: make([]T, capacity),
	}
	rb.cond = sync.NewCond(&rb.mu)
	return rb
}

// Cap returns the maximum capacity of the buffer.
func (r *RingBuffer[T]) Cap() int {
	return len(r.buf)
}

// Len returns the current number of buffered elements.
func (r *RingBuffer[T]) Len() int {
	r.mu.Lock()
	n := r.count
	r.mu.Unlock()
	return n
}

// Close marks the buffer closed and wakes any blocked readers.
func (r *RingBuffer[T]) Close() {
	r.mu.Lock()
	r.closed = true
	r.cond.Broadcast()
	r.mu.Unlock()
}

// Write appends as many elements from src as fit without overwriting unread data.
// Returns the number of elements written.
func (r *RingBuffer[T]) Write(src []T) int {
	if len(src) == 0 {
		return 0
	}
	r.mu.Lock()
	free := len(r.buf) - r.count
	n := len(src)
	if n > free {
		n = free
	}
	if n > 0 {
		first := len(r.buf) - r.tail
		if first > n {
			first = n
		}
		copy(r.buf[r.tail:r.tail+first], src[:first])
		if n > first {
			copy(r.buf[0:n-first], src[first:n])
		}
		r.tail = (r.tail + n) % len(r.buf)
		r.count += n
		r.cond.Signal()
	}
	r.mu.Unlock()
	return n
}

// WriteOverwrite appends elements from src, dropping oldest elements if the buffer is full.
// Useful for non-critical telemetry like constellation display buffers.
func (r *RingBuffer[T]) WriteOverwrite(src []T) {
	if len(src) == 0 {
		return
	}
	r.mu.Lock()
	capLen := len(r.buf)
	if len(src) >= capLen {
		copy(r.buf, src[len(src)-capLen:])
		r.head = 0
		r.tail = 0
		r.count = capLen
		r.cond.Signal()
		r.mu.Unlock()
		return
	}
	overflow := r.count + len(src) - capLen
	if overflow > 0 {
		r.head = (r.head + overflow) % capLen
		r.count -= overflow
	}
	first := capLen - r.tail
	if first > len(src) {
		first = len(src)
	}
	copy(r.buf[r.tail:r.tail+first], src[:first])
	if len(src) > first {
		copy(r.buf[0:len(src)-first], src[first:])
	}
	r.tail = (r.tail + len(src)) % capLen
	r.count += len(src)
	r.cond.Signal()
	r.mu.Unlock()
}

// WriteS16IQ converts interleaved int16 IQ pairs into complex64 directly in the ring buffer.
// numSamples is the number of IQ pairs (len(src) >= numSamples*2).
func WriteS16IQ(r *RingBuffer[complex64], src []int16, numSamples int) int {
	if numSamples <= 0 {
		return 0
	}
	r.mu.Lock()
	free := len(r.buf) - r.count
	n := numSamples
	if n > free {
		n = free
	}
	capLen := len(r.buf)
	tail := r.tail
	const inv32768 = float32(1.0 / 32768.0)
	for i := 0; i < n; i++ {
		r.buf[tail] = complex(float32(src[i*2])*inv32768, float32(src[i*2+1])*inv32768)
		tail++
		if tail == capLen {
			tail = 0
		}
	}
	if n > 0 {
		r.tail = tail
		r.count += n
		r.cond.Signal()
	}
	r.mu.Unlock()
	return n
}

// WriteS8IQ converts interleaved int8 IQ pairs into complex64 directly in the ring buffer.
// numSamples is the number of IQ pairs (len(src) >= numSamples*2).
func WriteS8IQ(r *RingBuffer[complex64], src []int8, numSamples int) int {
	if numSamples <= 0 {
		return 0
	}
	r.mu.Lock()
	free := len(r.buf) - r.count
	n := numSamples
	if n > free {
		n = free
	}
	capLen := len(r.buf)
	tail := r.tail
	const inv128 = float32(1.0 / 128.0)
	for i := 0; i < n; i++ {
		r.buf[tail] = complex(float32(src[i*2])*inv128, float32(src[i*2+1])*inv128)
		tail++
		if tail == capLen {
			tail = 0
		}
	}
	if n > 0 {
		r.tail = tail
		r.count += n
		r.cond.Signal()
	}
	r.mu.Unlock()
	return n
}

// Read copies up to len(dst) elements out of the buffer without blocking.
func (r *RingBuffer[T]) Read(dst []T) int {
	r.mu.Lock()
	n := r.readLocked(dst)
	r.mu.Unlock()
	return n
}

// ReadExactBlocking blocks until at least len(dst) elements are available or the buffer is closed.
// Returns the number of elements read and false if closed before enough elements arrived.
func (r *RingBuffer[T]) ReadExactBlocking(dst []T) (int, bool) {
	need := len(dst)
	if need == 0 {
		return 0, true
	}
	r.mu.Lock()
	for r.count < need && !r.closed {
		r.cond.Wait()
	}
	if r.count < need {
		r.mu.Unlock()
		return 0, false
	}
	n := r.readLocked(dst)
	r.mu.Unlock()
	return n, true
}

// ReadAtLeastBlocking blocks until at least min elements are available or the buffer is closed,
// then drains up to len(dst) elements (or all available if dst is nil/resized by caller).
// Returns (readCount, totalAvailableBeforeRead, ok).
func (r *RingBuffer[T]) ReadAtLeastBlocking(min int, dst []T) (int, bool) {
	if min <= 0 {
		min = 1
	}
	r.mu.Lock()
	for r.count < min && !r.closed {
		r.cond.Wait()
	}
	if r.count < min {
		r.mu.Unlock()
		return 0, false
	}
	n := r.readLocked(dst)
	r.mu.Unlock()
	return n, true
}

func (r *RingBuffer[T]) readLocked(dst []T) int {
	n := len(dst)
	if n > r.count {
		n = r.count
	}
	if n == 0 {
		return 0
	}
	first := len(r.buf) - r.head
	if first > n {
		first = n
	}
	copy(dst[:first], r.buf[r.head:r.head+first])
	if n > first {
		copy(dst[first:n], r.buf[0:n-first])
	}
	r.head = (r.head + n) % len(r.buf)
	r.count -= n
	return n
}
