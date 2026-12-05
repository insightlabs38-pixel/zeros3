package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"testing"
)

func TestMA58WriterContract(t *testing.T) {
	for _, size := range []int{0, 1, xdPieceSize - 1, xdPieceSize, xdPieceSize + 11, 3 * xdPieceSize} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			var w rgBlob
			data := make([]byte, size)
			for i := range data {
				data[i] = byte(i*127 + size)
			}
			n, err := io.Copy(&w, bytes.NewReader(data))
			var ends []int
			for i := xdPieceSize; i < size; i += xdPieceSize {
				ends = append(ends, i)
			}
			if size > 0 {
				ends = append(ends, size)
			}
			if !bytes.Equal(data, w.b) || !slices.Equal(ends, w.finish()) || !slices.Equal(ends, w.finish()) {
				t.Fatal("writer pieces or bytes differ")
			}
			t.Logf("MA58WRITER size=%d returned=%d pieces=%v sha=%x err=%v", size, n, ends, sha256.Sum256(w.b), err)
			if err != nil || n != int64(size) {
				t.Fatalf("io.Writer count mismatch with intact payload: %d/%d: %v", n, size, err)
			}
		})
	}
}

func TestMA58WriterAlignedContract(t *testing.T) {
	var w rgBlob
	a := bytes.Repeat([]byte{0x91}, 7001)
	b := bytes.Repeat([]byte{0x82}, xdPieceSize+207)
	n, e := w.Write(a)
	w.align(-1)
	m, f := w.Write(b)
	want := append(slices.Clone(a), b...)
	ends := []int{len(a), len(a) + xdPieceSize, len(want)}
	if !bytes.Equal(w.b, want) || !slices.Equal(w.finish(), ends) {
		t.Fatal("explicit alignment boundary changed")
	}
	t.Logf("MA58ALIGN actual=%d declared=%d/%d exact=%x", len(w.b), n, m, sha256.Sum256(w.b))
	if n != len(a) || m != len(b) || e != nil || f != nil {
		t.Fatal("aligned writes must return exact counts")
	}
}
