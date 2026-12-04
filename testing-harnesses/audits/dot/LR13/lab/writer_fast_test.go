package main

import (
	"bytes"
	"io"
	"sync"
	"testing"
)

type slowWriter struct{ b *bytes.Buffer }

func (w slowWriter) Write(p []byte) (int, error) { return w.b.Write(p) }

func TestLR13WriterKeepsCloseOwnership(t *testing.T) {
	want := bytes.Repeat([]byte{1, 2, 3, 4, 5}, 13923)
	for _, drop := range []bool{true, false} {
		var wg sync.WaitGroup
		wg.Add(1)
		b := &trackedBody{Reader: bytes.NewReader(want), wg: &wg}
		var got bytes.Buffer
		var w io.Writer = slowWriter{&got}
		if drop {
			w = io.Discard
		}
		var x io.WriterTo = b
		n, err := x.WriteTo(w)
		if err != nil || n != int64(len(want)) || (!drop && !bytes.Equal(got.Bytes(), want)) {
			t.Fatalf("size=%d error=%v", n, err)
		}
		if b.wg != &wg {
			t.Fatal("ownership changed")
		}
		b.Close()
		if b.wg != &wg {
			t.Fatal("ownership changed")
		}
		b.Close()
		wg.Wait()
	}
}
