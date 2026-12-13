package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Common audited-index kernel: only the width and field decoding differ.
func ma2839Rows(p []byte, width int, checksum uint32, end uint64) ([]packEntry, error) {
	if len(p)%width != 0 || crc32.Checksum(p, packCRC) != checksum {
		return nil, fmt.Errorf("trial layout checksum or length")
	}
	n := len(p) / width
	r := make([]packEntry, n)
	var seen packDigestSet
	seen.reset(uint64(n))
	next := uint64(packHeaderSize)
	for i := range r {
		b := p[i*width:][:width]
		e := &r[i]
		e.v2 = true
		copy(e.sha[:], b)
		if width == 40 {
			e.off = uint64(binary.LittleEndian.Uint32(b[32:]))
			e.stored = binary.LittleEndian.Uint32(b[36:])
			e.logical = e.stored
		} else {
			e.off = binary.LittleEndian.Uint64(b[32:])
			e.stored = binary.LittleEndian.Uint32(b[40:])
			e.logical = binary.LittleEndian.Uint32(b[44:])
			e.codec = b[48]
			if e.codec != packCodecRaw || !allZero(b[49:]) {
				return nil, fmt.Errorf("not raw V2")
			}
		}
		if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
			return nil, err
		}
		if e.off != next+16 {
			return nil, fmt.Errorf("trial row offset")
		}
		next = e.off + uint64(e.stored)
		if next > end {
			return nil, fmt.Errorf("trial payload overlaps index")
		}
		seen.add(&e.sha)
	}
	if next != end {
		return nil, fmt.Errorf("trial extent")
	}
	if err := seen.check(n, func(i int) *[32]byte { return &r[i].sha }); err != nil {
		return nil, err
	}
	return r, nil
}

func ma2839Index(rows []packEntry) *packState {
	recs := make([]locRec, len(rows))
	for i := range rows {
		recs[i] = mkLocRec(&rows[i], 0, tierHot)
	}
	s := &packState{packs: []packInfo{{id: "audit-raw", tier: tierHot}}}
	s.index(recs)
	return s
}

func TestMA2839LayoutAndLocator(t *testing.T) {
	input := os.Getenv("MA2839_INPUT")
	if input == "" {
		t.Skip("native pack metadata measurement")
	}
	p, e := os.ReadFile(input)
	mustOK(t, e)
	want, id, e := readPackLayout(bytes.NewReader(p), int64(len(p)))
	mustOK(t, e)
	if sha256.Sum256(p[:len(p)-64]) != id {
		t.Fatal("input body identity")
	}
	ft := p[len(p)-64:]
	at := binary.LittleEndian.Uint64(ft[16:])
	base := p[at : len(p)-64]
	stockCRC := binary.LittleEndian.Uint32(ft[56:])
	slim := make([]byte, 40*len(want))
	for i, w := range want {
		if !w.v2 || w.codec != packCodecRaw || w.stored != w.logical || w.off >= 1<<32 {
			t.Fatal("raw-only fixture")
		}
		b := slim[40*i:][:40]
		copy(b, w.sha[:])
		binary.LittleEndian.PutUint32(b[32:], uint32(w.off))
		binary.LittleEndian.PutUint32(b[36:], w.stored)
	}
	slimCRC := crc32.Checksum(slim, packCRC)
	validate := func(p []byte, width int, crc uint32) *packState {
		got, e := ma2839Rows(p, width, crc, at)
		mustOK(t, e)
		if !slices.Equal(got, want) {
			t.Fatal("layout differs from native")
		}
		return ma2839Index(got)
	}
	x, y := validate(base, 52, stockCRC), validate(slim, 40, slimCRC)
	for i := range want {
		a, b := x.best(&want[i].sha), y.best(&want[i].sha)
		if a == nil || b == nil || *a != *b {
			t.Fatalf("native locator row %d differs", i)
		}
	}
	mode, kind := os.Getenv("MA2839_MODE"), os.Getenv("MA2839_KIND")
	samples := 16
	if len(want) > 100000 {
		samples = 5
	}
	index, width, crc := base, 52, stockCRC
	if mode == "raw40" {
		index, width, crc = slim, 40, slimCRC
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	c, u := df72CPU(), time.Now()
	var state *packState
	var parsed []packEntry
	for i := 0; i < samples; i++ {
		parsed, e = ma2839Rows(index, width, crc, at)
		if e != nil {
			t.Fatal(e)
		}
		if kind == "locator" {
			state = ma2839Index(parsed)
		}
	}
	cpu, wall := df72CPU()-c, time.Since(u)
	runtime.ReadMemStats(&after)
	if !slices.Equal(parsed, want) {
		t.Fatal("timed decode differs")
	}
	if state != nil && state.distinct() != len(want) {
		t.Fatal("native locator count")
	}
	t.Logf("MA2839 kind=%s arm=%s pair=%s rows=%d samples=%d exact=%x alloc=%d cpu=%d wall=%d", kind, mode, os.Getenv("MA2839_PAIR"), len(want), samples, id, after.TotalAlloc-before.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
