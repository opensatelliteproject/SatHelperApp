package ringbuf

import (
	"testing"
)

func TestRingBufferWrapAround(t *testing.T) {
	rb := New[complex64](8)
	in1 := []complex64{1 + 2i, 3 + 4i, 5 + 6i, 7 + 8i, 9 + 10i}
	if n := rb.Write(in1); n != len(in1) {
		t.Fatalf("wrote %d, want %d", n, len(in1))
	}

	out1 := make([]complex64, 3)
	if n := rb.Read(out1); n != 3 {
		t.Fatalf("read %d, want 3", n)
	}
	for i := 0; i < 3; i++ {
		if out1[i] != in1[i] {
			t.Fatalf("out1[%d] = %v, want %v", i, out1[i], in1[i])
		}
	}

	// Wrap around tail past end of slice
	in2 := []complex64{11 + 12i, 13 + 14i, 15 + 16i, 17 + 18i, 19 + 20i}
	if n := rb.Write(in2); n != len(in2) {
		t.Fatalf("wrote %d, want %d", n, len(in2))
	}
	if rb.Len() != 7 {
		t.Fatalf("len = %d, want 7", rb.Len())
	}

	out2 := make([]complex64, 7)
	if n := rb.Read(out2); n != 7 {
		t.Fatalf("read %d, want 7", n)
	}
	want := append(in1[3:], in2...)
	for i := range want {
		if out2[i] != want[i] {
			t.Fatalf("out2[%d] = %v, want %v", i, out2[i], want[i])
		}
	}
}

func TestRingBufferBlockingAndClose(t *testing.T) {
	rb := New[byte](64)
	done := make(chan bool, 1)
	go func() {
		dst := make([]byte, 16)
		_, ok := rb.ReadExactBlocking(dst)
		done <- ok
	}()

	rb.Close()
	if ok := <-done; ok {
		t.Fatal("expected ReadExactBlocking to return false after Close")
	}
}

func TestWriteS16IQ(t *testing.T) {
	rb := New[complex64](4)
	in := []int16{16384, -16384, 32767, 0}
	if n := WriteS16IQ(rb, in, 2); n != 2 {
		t.Fatalf("wrote %d, want 2", n)
	}
	out := make([]complex64, 2)
	rb.Read(out)
	if real(out[0]) != 0.5 || imag(out[0]) != -0.5 {
		t.Fatalf("unexpected sample 0: %v", out[0])
	}
}

func BenchmarkNewRingBuffer_Complex64_64K(b *testing.B) {
	const chunk = 65536
	rb := New[complex64](chunk * 4)
	in := make([]complex64, chunk)
	out := make([]complex64, chunk)
	for i := range in {
		in[i] = complex(float32(i), float32(-i))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rb.Write(in)
		rb.Read(out)
	}
}
