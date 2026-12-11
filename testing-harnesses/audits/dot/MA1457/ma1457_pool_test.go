package main

import (
	"bytes"
	"compress/flate"
	"io"
	"sync"
)

type ma1457Slot struct {
	writer *flate.Writer
	dst    io.Writer
	n      int
}

func (s *ma1457Slot) Write(p []byte) (int, error) {
	if s.dst != nil {
		return s.dst.Write(p)
	}
	s.n += len(p)
	return len(p), nil
}

var ma1457SafePool [10]sync.Pool
var ma1457PinPool [10]sync.Pool

func ma1457WithSlot(level int, b []byte, dst io.Writer) int {
	s, _ := ma1457SafePool[level].Get().(*ma1457Slot)
	if s == nil {
		s = &ma1457Slot{dst: dst}
		s.writer, _ = flate.NewWriter(s, level)
	} else {
		s.dst = dst
		s.n = 0
		s.writer.Reset(s)
	}
	_, e1 := s.writer.Write(b)
	e2 := s.writer.Close()
	if e1 != nil || e2 != nil {
		panic("retained research writer failed")
	}
	n := s.n
	s.dst = nil
	s.n = 0
	ma1457SafePool[level].Put(s)
	return n
}

func ma1457Deflate(b []byte, level int) []byte {
	var out bytes.Buffer
	ma1457WithSlot(level, b, &out)
	return out.Bytes()
}
func ma1457CountIndirect(b []byte, level int) int {
	var c dwDcore_countWriter
	ma1457WithSlot(level, b, &c)
	return c.n
}
func ma1457CountInline(b []byte, level int) int { return ma1457WithSlot(level, b, nil) }

// Diagnostic only: this directly assumes a successful Close on the pinned
// Go build released the prior destination. Do not deploy this arm.
func ma1457CountPinnedReset(b []byte, level int) int {
	var c dwDcore_countWriter
	w, _ := ma1457PinPool[level].Get().(*flate.Writer)
	if w == nil {
		w, _ = flate.NewWriter(&c, level)
	} else {
		w.Reset(&c)
	}
	if _, e := w.Write(b); e != nil {
		panic(e)
	}
	if e := w.Close(); e != nil {
		panic(e)
	}
	ma1457PinPool[level].Put(w)
	return c.n
}
