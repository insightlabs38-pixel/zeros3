package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type reads159 struct {
	r        io.ReaderAt
	n, calls int64
}

func (r *reads159) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.calls++
	r.n += int64(n)
	return n, e
}

type tail159 struct {
	io.ReaderAt
	body int64
	mode int
}

func (r tail159) ReadAt(p []byte, off int64) (int, error) {
	if r.mode == 1 && off < r.body && off+int64(len(p)) >= r.body-1 {
		n := int(r.body - 1 - off)
		if n < 0 {
			n = 0
		}
		got, _ := r.ReaderAt.ReadAt(p[:n], off)
		return got, io.ErrUnexpectedEOF
	}
	n, e := r.ReaderAt.ReadAt(p, off)
	if r.mode == 2 && off == r.body && n > 0 {
		p[0] ^= 1
	}
	return n, e
}
func TestMA159ProofOrder(t *testing.T) {
	g, verify, f, body := genFixture159(t, 6000, 13, 3)
	if e := verify(); e != nil {
		t.Fatal(e)
	}
	if e := g.check(); e != nil {
		t.Fatal(e)
	}
	q := g.meta.Buckets[0].Count
	g.meta.Buckets[0].Count++
	for _, fn := range []func(io.ReaderAt) error{
		func(r io.ReaderAt) error { return scanGeneration159(g, r, body, 64<<10, true) },
		func(r io.ReaderAt) error { return scanParallel159(g, r, body, 64<<10, true) },
	} {
		if e := fn(f); e == nil || !strings.Contains(e.Error(), "the trailer says") {
			t.Fatalf("no ordinary structural refusal: %v", e)
		}
		if e := fn(tail159{f, body, 2}); e == nil || !strings.Contains(e.Error(), "checksum mismatch") {
			t.Fatalf("wrong checksum/structure precedence: %v", e)
		}
		if e := fn(tail159{f, body, 1}); e == nil || !strings.Contains(e.Error(), "unable to read complete body") {
			t.Fatalf("wrong short-read precedence: %v", e)
		}
	}
	g.meta.Buckets[0].Count = q
	if e := scanParallel159(g, f, body, 64<<10, true); !errors.Is(e, nil) {
		t.Fatalf("clean adoption changed %v", e)
	}
}

func TestMA159WideHistoryFallback(t *testing.T) {
	g, verify, f, body := genFixture159(t, 1, 1, 32000)
	if e := verify(); e != nil {
		t.Fatal(e)
	}
	if e := g.check(); e != nil {
		t.Fatal(e)
	}
	huge := false
	for _, n := range g.meta.Hist.Len {
		if n > 1<<20 {
			huge = true
		}
	}
	if !huge {
		t.Fatal("fixture missed wide history page")
	}
	if e := scanGeneration159(g, f, body, 64<<10, true); e != nil {
		t.Fatal(e)
	}
}
