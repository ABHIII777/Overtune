package audio

import "sync/atomic"

// RingBuffer is a bounded, lock-free single-producer/single-consumer circular buffer
// for interleaved float32 PCM samples. ReadInto and Write perform zero heap allocations
// and take no mutexes, making ReadInto safe for real-time audio callbacks.
type RingBuffer struct {
	buf      []float32
	cap      uint64
	readIdx  atomic.Uint64
	writeIdx atomic.Uint64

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
		cap: uint64(capacitySamples),
	}
}

// Write appends up to len(src) samples into the buffer without blocking or allocating.
// Must be called from a single producer goroutine.
func (r *RingBuffer) Write(src []float32) int {
	if len(src) == 0 {
		return 0
	}
	w := r.writeIdx.Load()
	rd := r.readIdx.Load()
	avail := r.cap - (w - rd)
	n := uint64(len(src))
	if n > avail {
		n = avail
	}
	if n > 0 {
		pos := w % r.cap
		first := r.cap - pos
		if first > n {
			first = n
		}
		copy(r.buf[pos:pos+first], src[:first])
		if n > first {
			copy(r.buf[0:n-first], src[first:n])
		}
		r.writeIdx.Store(w + n)
	}
	return int(n)
}

// ReadInto copies up to len(dst) samples into dst without allocating or locking.
// Must be called from a single consumer thread (the real-time audio callback).
func (r *RingBuffer) ReadInto(dst []float32) int {
	if len(dst) == 0 {
		return 0
	}
	rd := r.readIdx.Load()
	w := r.writeIdx.Load()
	avail := w - rd
	n := uint64(len(dst))
	if n > avail {
		n = avail
	}
	if n > 0 {
		pos := rd % r.cap
		first := r.cap - pos
		if first > n {
			first = n
		}
		copy(dst[:first], r.buf[pos:pos+first])
		if n > first {
			copy(dst[first:n], r.buf[0:n-first])
		}
		r.readIdx.Store(rd + n)
	}

	if int(n) < len(dst) {
		clear(dst[n:])
		if !r.eof.Load() {
			r.underrun.Add(1)
		}
	}
	return int(n)
}

// Available returns the number of samples currently buffered for reading.
func (r *RingBuffer) Available() int {
	w := r.writeIdx.Load()
	rd := r.readIdx.Load()
	if w < rd {
		return 0
	}
	return int(w - rd)
}

// Capacity returns the total sample capacity of the ring buffer.
func (r *RingBuffer) Capacity() int {
	return int(r.cap)
}

// Free returns the remaining writable capacity in samples.
func (r *RingBuffer) Free() int {
	avail := uint64(r.Available())
	if avail >= r.cap {
		return 0
	}
	return int(r.cap - avail)
}

// Reset clears all buffered samples and resets EOF/underrun counters.
// Should be called when producer and consumer are idle or deck is deactivated.
func (r *RingBuffer) Reset() {
	r.eof.Store(false)
	r.underrun.Store(0)
	r.readIdx.Store(0)
	r.writeIdx.Store(0)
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
