package scaffold

import (
	"errors"
	"io"
	"testing"
)

type gen02d3bWriter struct {
	n     int
	err   error
	calls int
}

func (w *gen02d3bWriter) Write(p []byte) (int, error) {
	w.calls++
	return w.n, w.err
}

func TestGEN02D3BWriteModelBytesComplete(t *testing.T) {
	w := &gen02d3bWriter{n: 4}
	if err := writeModelBytes(w, []byte("test")); err != nil {
		t.Fatalf("complete write: %v", err)
	}
	if w.calls != 1 {
		t.Fatalf("expected one write, got %d", w.calls)
	}
}

func TestGEN02D3BWriteModelBytesShort(t *testing.T) {
	for _, n := range []int{0, 2, 3} {
		w := &gen02d3bWriter{n: n}
		if err := writeModelBytes(w, []byte("test")); !errors.Is(err, io.ErrShortWrite) {
			t.Errorf("n=%d: expected io.ErrShortWrite, got %v", n, err)
		}
	}
}

func TestGEN02D3BWriteModelBytesError(t *testing.T) {
	sentinel := errors.New("write failed")
	w := &gen02d3bWriter{n: 2, err: sentinel}
	if err := writeModelBytes(w, []byte("test")); !errors.Is(err, sentinel) {
		t.Fatalf("expected original error, got %v", err)
	}
}

func TestGEN02D3BWriteModelBytesEmpty(t *testing.T) {
	w := &gen02d3bWriter{n: 0}
	if err := writeModelBytes(w, nil); err != nil {
		t.Fatalf("empty write: %v", err)
	}
}
