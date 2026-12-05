package main

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

func TestMA82HistoryWindowEdge(t *testing.T) {
	hist := make([]byte, 65536)
	for i := range hist {
		hist[i] = byte(i*19 + i/29)
	}
	original := bytes.Clone(hist)
	for _, off := range []int{1, 2, 513, 65534, 65535} {
		for _, n := range []int{4, 127, 65552} {
			p := make([]byte, n+5)
			for i := 0; i < n; i++ {
				p[i] = hist[len(hist)-off+i%off]
			}
			copy(p[n:], []byte{1, 2, 3, 4, 5})
			seq := []hcLz4z3Seq{{Lit: 0, Match: n, Off: off}, {Lit: 5}}
			v, e := hcLz4z3BuildH(hist, p, seq)
			if e != nil {
				t.Fatalf("offset=%d body=%d build=%v", off, n, e)
			}
			z, _, e := hcLz4z3DecodeH(v, hist, len(p), hcLz4z3Limits{})
			if e != nil || !bytes.Equal(z, p) {
				t.Fatalf("offset=%d body=%d decode=%v", off, n, e)
			}
		}
	}
	if !bytes.Equal(hist, original) {
		t.Fatal("history changed")
	}
	fmt.Println("cross-window and overlap boundary fixtures=15")
}
func TestMA82FramePartialBody(t *testing.T) {
	v := ma82Read(t, "checker.ind.b4.frame.lz4")
	p, r, _, e := hcLz4z3AnalyzeFrames(v, hcLz4z3Limits{})
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []int{0, 17, 65535, len(p) - 1} {
		if e = hcLz4z3ReplayFrames(io.Discard, r, bytes.NewReader(p[:k]), hcLz4z3Limits{}); e == nil {
			t.Fatalf("accepted truncated payload at %d", k)
		}
	}
}
