package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA143SourceProbe(t *testing.T) {
	mode, shape, path := os.Getenv("ZS_MA143_MODE"), os.Getenv("ZS_MA143_SHAPE"), os.Getenv("ZS_MA143_PATH")
	if mode == "" || shape == "" || path == "" {
		t.Skip("set source probe mode, shape and path")
	}
	width, e := strconv.Atoi(os.Getenv("ZS_MA143_WIDTH"))
	if e != nil || width < 8 {
		t.Fatal("bad input width", width, e)
	}
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	groups := make([][][32]byte, 4)
	for i := range groups {
		groups[i] = pack142(t, s, tierWarm, 1+i*100000, 96, width, nil)
	}
	var keys [][32]byte
	switch shape {
	case "one":
		keys = groups[0]
	case "grouped":
		for _, g := range groups {
			keys = append(keys, g...)
		}
	case "alternating":
		for i := range groups[0] {
			for _, g := range groups {
				keys = append(keys, g[i])
			}
		}
	default:
		t.Fatal("bad shape", shape)
	}
	batch := make([]compactCandidate, len(keys))
	for i, k := range keys {
		batch[i] = compactCandidate{sum: k, size: int64(width)}
	}
	read := s.casRead
	with := func(sum [32]byte, h *packHandles) ([]byte, error) { return s.casReadH(sum, nil, h) }
	if path == "raw" {
		read = s.readRawCarryCandidate
		with = s.readRawCarryCandidateH
	}
	skip := func(_ compactCandidate, e error) error { return e }
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	tier142Opens.Store(0)
	tier142Tracing.Store(os.Getenv("ZS_MA143_TRACE") != "0")
	start := time.Now()
	var staged string
	var rows []packEntry
	if path == "serial-dict" {
		t.Setenv("ZEROS3_MAINT_WORKERS", "1")
		comp := newBlockCompressor(true, 12)
		if mode == "handle" {
			staged, rows, e = s.stagePackWithinH(tierWarm, batch, read, with, skip, comp, -1, nil, nil)
		} else {
			staged, rows, e = s.stagePackWithin(tierWarm, batch, read, skip, comp, -1, nil, nil)
		}
	} else {
		bld := open139(t)
		if mode == "handle" {
			e = s.stageRecordsParallelH(bld, batch, read, with, skip, nil, 2, nil)
		} else {
			e = s.stageRecordsParallel(bld, batch, read, skip, nil, 2, nil)
		}
		if e == nil {
			staged, rows, e = bld.Finish()
		}
	}
	wall := time.Since(start)
	tier142Tracing.Store(false)
	runtime.ReadMemStats(&m1)
	mustOK(t, e)
	n, dicts := 0, 0
	info, _, e := verifyPackFileWhile(staged, func(row packEntry, data, stored []byte) bool {
		if isPackDict(row.codec) {
			dicts++
			return true
		}
		if n >= len(keys) || row.sha != keys[n] || len(data) != width || len(stored) != int(row.stored) {
			t.Fatal("output reordered/corrupt", n)
		}
		n++
		return true
	})
	mustOK(t, e)
	if n != len(keys) || len(rows) != n+dicts {
		t.Fatal("wrong native count", n, dicts, len(rows))
	}
	fmt.Printf("STAGE143\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n",
		mode, shape, path, width, n, dicts, tier142Opens.Load(), wall.Microseconds(), m1.TotalAlloc-m0.TotalAlloc, info.id)
}
func TestMA143CorruptSource(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	dst := pack142(t, s, tierWarm, 99, 4, 4096, nil)
	id := dst[0]
	orig, e := s.casRead(id)
	mustOK(t, e)
	flipPackedByte(t, s, id)
	var h packHandles
	defer h.close()
	old, e0 := s.casRead(id)
	got, e1 := s.casReadH(id, nil, &h)
	if e0 == nil || e1 == nil || len(old) != 0 || len(got) != 0 || e0.Error() != e1.Error() {
		t.Fatal("verified reader mismatch", e0, e1)
	}
	raw, e0 := s.readRawCarryCandidate(id)
	cached, e1 := s.readRawCarryCandidateH(id, &h)
	if e0 != nil || e1 != nil || bytes.Equal(raw, orig) || !bytes.Equal(raw, cached) {
		t.Fatal("raw-defer path state changed", e0, e1)
	}
	b := open139(t)
	b.Add(id, cached)
	out, _, e := b.Finish()
	mustOK(t, e)
	if _, _, e := verifyPackFileWhile(out, nil); e == nil {
		t.Fatal("unverified raw bytes escaped staged pack verification")
	}
}
