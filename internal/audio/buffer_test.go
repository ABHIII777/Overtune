package audio

import "testing"

func TestRingBufferWriteReadWrapAndUnderrun(t *testing.T) {
	rb := NewRingBuffer(8)

	written := rb.Write([]float32{1, 2, 3, 4, 5, 6})
	if written != 6 || rb.Available() != 6 || rb.Free() != 2 {
		t.Fatalf("unexpected write state: written=%d avail=%d free=%d", written, rb.Available(), rb.Free())
	}

	out := make([]float32, 4)
	n := rb.ReadInto(out)
	if n != 4 || out[0] != 1 || out[3] != 4 {
		t.Fatalf("unexpected read: n=%d out=%v", n, out)
	}

	// Wrap-around write.
	written = rb.Write([]float32{7, 8, 9, 10})
	if written != 4 {
		t.Fatalf("expected wrapped write of 4, got %d", written)
	}

	out2 := make([]float32, 8)
	n = rb.ReadInto(out2)
	if n != 6 {
		t.Fatalf("expected 6 samples before underrun, got %d", n)
	}
	if out2[0] != 5 || out2[5] != 10 || out2[6] != 0 || out2[7] != 0 {
		t.Fatalf("unexpected wrapped read output: %v", out2)
	}
	if rb.Underruns() != 1 {
		t.Fatalf("expected 1 underrun, got %d", rb.Underruns())
	}

	rb.MarkEOF()
	if !rb.IsEOF() {
		t.Fatal("expected IsEOF to be true when empty and marked")
	}
}
