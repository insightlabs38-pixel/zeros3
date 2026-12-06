package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func pack142(t *testing.T, s *Store, dest tier, first, n, width int, extra []byte) [][32]byte {
	t.Helper()
	b, e := s.newPackBuilder(dest, nil, n+1)
	mustOK(t, e)
	defer b.Abort()
	sums := make([][32]byte, 0, n+1)
	for i := 0; i < n; i++ {
		buf := make([]byte, width)
		for j := range buf {
			buf[j] = byte(((i*13 + first) + j*17) % 251)
		}
		binary.LittleEndian.PutUint64(buf, uint64(first+i))
		digest := sha256.Sum256(buf)
		b.Add(digest, buf)
		sums = append(sums, digest)
	}
	if extra != nil {
		digest := sha256.Sum256(extra)
		b.Add(digest, extra)
		sums = append(sums, digest)
	}
	path, entries, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPack(dest, path, entries)
	mustOK(t, e)
	return sums
}

func TestMA142PackProof(t *testing.T) {
	mode, shape := os.Getenv("ZS_MA142_MODE"), os.Getenv("ZS_MA142_SHAPE")
	if mode == "" || shape == "" {
		t.Skip("set mode and shape")
	}
	width, e := strconv.Atoi(os.Getenv("ZS_MA142_WIDTH"))
	if e != nil || width < 8 {
		t.Fatal("width", width, e)
	}
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	d := tierWarm
	if strings.HasPrefix(shape, "cold-") {
		d = tierCold
		shape = strings.TrimPrefix(shape, "cold-")
	}
	groups := make([][][32]byte, 4)
	for i := range groups {
		groups[i] = pack142(t, s, d, 1+i*100000, 96, width, nil)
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
		t.Fatal("shape not recognized", shape)
	}
	runtime.GC()
	var a, bm runtime.MemStats
	runtime.ReadMemStats(&a)
	tier142Opens.Store(0)
	tier142Tracing.Store(os.Getenv("ZS_MA142_TRACE") != "0")
	t0 := time.Now()
	errByRecord := make([]error, len(keys))
	parallelForState(len(keys), 2, 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, i int) {
			if mode == "handle" {
				errByRecord[i] = s.copyAtTierH(keys[i], d, nil, h)
			} else {
				errByRecord[i] = s.copyAtTier(keys[i], d, nil)
			}
		})
	wall := time.Since(t0)
	tier142Tracing.Store(false)
	runtime.ReadMemStats(&bm)
	var token [32]byte
	for i, k := range keys {
		mustOK(t, errByRecord[i])
		for j, v := range k {
			token[j] ^= v
		}
	}
	fmt.Printf("PROOF142\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%x\n", mode, d.String(), shape, width, len(keys), tier142Opens.Load(), wall.Microseconds(), bm.TotalAlloc-a.TotalAlloc, token)
}

func TestMA142HandleFallback(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	var h packHandles
	defer h.close()
	d := tierWarm
	raw := make([]byte, 4096)
	for j := range raw {
		raw[j] = byte((j * 17) % 251)
	}
	key := sha256.Sum256(raw)
	pack142(t, s, d, 11, 5, 4096, raw)
	pack142(t, s, d, 21, 5, 4096, raw)
	mustOK(t, s.copyAtTierH(key, d, nil, &h))
	if h.f == nil {
		t.Fatal("no cached handle")
	}
	locs := s.packSnap().appendLocs(nil, key)
	if len(locs) != 2 {
		t.Fatal("missing duplicate", len(locs))
	}
	primary := locs[0]
	skip := map[int32]bool{locs[1].pack: true}
	expect := func(dest tier, skip map[int32]bool) {
		a, b := s.copyAtTier(key, dest, skip), s.copyAtTierH(key, dest, skip, &h)
		if (a == nil) != (b == nil) || a != nil && a.Error() != b.Error() {
			t.Fatalf("precedence differs: baseline %v cached %v", a, b)
		}
	}
	expect(tierCold, nil)
	expect(d, map[int32]bool{primary.pack: true, locs[1].pack: true})
	h.close()
	flipPackedByte(t, s, key)
	expect(d, nil)
	expect(d, skip)
	mustOK(t, s.copyAtTierH(key, d, nil, &h))
	old := h.st
	mustOK(t, s.reloadPacks())
	mustOK(t, s.copyAtTierH(key, d, nil, &h))
	if h.st != s.packSnap() || h.st == old {
		t.Fatal("worker kept handle from a superseded pack snapshot")
	}
	loose := []byte("large-scale test verifies this local loose path")
	looseID := sha256.Sum256(loose)
	mustOK(t, s.casRepairPublish(looseID, loose))
	mustOK(t, s.copyAtTierH(looseID, tierHot, nil, &h))
	if s.copyAtTierH(looseID, tierWarm, nil, &h) == nil {
		t.Fatal("loose bytes accepted outside hot tier")
	}
}
