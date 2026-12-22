package audio

import (
	"sync"
	"sync/atomic"
)

// RingBuffer is a bounded, thread-safe circular buffer for interleaved float32 PCM samples.
// ReadInto performs zero heap allocations so it is safe to call from real-time audio callbacks.
type RingBuffer struct {
	mu       sync.Mutex
	buf      []float32
	cap      int
	readPos  int
	writePos int
	size     int

	eof      atomic.Bool
	underrun atomic.Uint64
}

// NewRingBuffer creates a RingBuffer with a fixed capacity in float32 samples.
func NewRingBuffer(capacitySamples int) *RingBuffer {
	if capacitySamples < 2 {
		capacitySamples = 2
	}
	return &RingBuffer{
		buf: make([]float32, capacitySamples),
		cap: capacitySamples,
	}
}

// Write appends up to len(src) samples into the buffer without blocking.
// Returns the number of samples actually written.
func (r *RingBuffer) Write(src []float32) int {
	if len(src) == 0 {
		return 0
	}
	r.mu.Lock()
	avail := r.cap - r.size
	n := len(src)
	if n > avail {
		n = avail
	}
	if n > 0 {
		first := r.cap - r.writePos
		if first > n {
			first = n
		}
		copy(r.buf[r.writePos:r.writePos+first], src[:first])
		if n > first {
			copy(r.buf[0:n-first], src[first:n])
		}
		r.writePos = (r.writePos + n) % r.cap
		r.size += n
	}
	r.mu.Unlock()
	return n
}

// ReadInto copies up to len(dst) samples into dst without allocating.
// If fewer than len(dst) samples are available, the remaining tail of dst is zero-filled
// and an underrun is recorded (unless EOF has been signaled).
func (r *RingBuffer) ReadInto(dst []float32) int {
	if len(dst) == 0 {
		return 0
	}
	r.mu.Lock()
	n := len(dst)
	if n > r.size {
		n = r.size
	}
	if n > 0 {
		first := r.cap - r.readPos
		if first > n {
			first = n
		}
		copy(dst[:first], r.buf[r.readPos:r.readPos+first])
		if n > first {
			copy(dst[first:n], r.buf[0:n-first])
		}
		r.readPos = (r.readPos + n) % r.cap
		r.size -= n
	}
	r.mu.Unlock()

	if n < len(dst) {
		clear(dst[n:])
		if !r.eof.Load() {
			r.underrun.Add(1)
		}
	}
	return n
}

// Available returns the number of samples currently buffered for reading.
func (r *RingBuffer) Available() int {
	r.mu.Lock()
	s := r.size
	r.mu.Unlock()
	return s
}

// Free returns the remaining writable capacity in samples.
func (r *RingBuffer) Free() int {
	r.mu.Lock()
	f := r.cap - r.size
	r.mu.Unlock()
	return f
}

// Reset clears all buffered samples and resets EOF/underrun counters.
func (r *RingBuffer) Reset() {
	r.mu.Lock()
	r.readPos = 0
	r.writePos = 0
	r.size = 0
	r.mu.Unlock()
	r.eof.Store(false)
	r.underrun.Store(0)
}

// MarkEOF signals that no more samples will be written for the current stream.
func (r *RingBuffer) MarkEOF() {
	r.eof.Store(true)
}

// IsEOF returns true if MarkEOF has been called and the buffer is empty.
func (r *RingBuffer) IsEOF() bool {
	return r.eof.Load() && r.Available() == 0
}

// Underruns returns the count of partial/empty reads before EOF.
func (r *RingBuffer) Underruns() uint64 {
	return r.underrun.Load()
}
