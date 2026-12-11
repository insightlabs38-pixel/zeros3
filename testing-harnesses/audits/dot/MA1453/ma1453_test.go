package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestMA1453BoundedProbeOrdinals(t *testing.T) {
	source := append(ma1453Corpus(t, false), ma1453Corpus(t, true)...)
	initSource := map[[32]byte][]byte{}
	var full []compactCandidate
	for _, b := range source {
		h := sha256.Sum256(b)
		if _, ok := initSource[h]; ok {
			continue
		}
		initSource[h] = b
		full = append(full, compactCandidate{sum: h, size: int64(len(b))})
	}
	if len(full) < 1050 {
		t.Fatal("insufficient real source records", len(full))
	}
	type output struct {
		legacy []byte
		cover  [][]byte
		m      *ma1453Memo
		log    [][32]byte
	}
	run := func(cs []compactCandidate, budget, mode int, fail, observe bool) output {
		m := &ma1453Memo{n: len(cs), mode: mode}
		if mode == 2 {
			m.m = make(map[[32]byte]bool, 2*packDictRecords)
		}
		var out output
		seen := map[[32]byte]int{}
		read := func(h [32]byte) ([]byte, error) {
			if observe {
				out.log = append(out.log, h)
			}
			if fail {
				seen[h]++
				if (h[0]%23 == 0 && seen[h] == 1) || (h[1]%19 == 0 && seen[h] == 2) {
					return nil, errors.New("synthetic transient read failure")
				}
			}
			return initSource[h], nil
		}
		out.legacy = ma1453Legacy(cs, read, m, mode != 0)
		out.cover = ma1453Cover(cs, read, budget, m, mode != 0)
		out.m = m
		return out
	}
	for _, n := range []int{44, 127, 129, 256, 511, 1025, 1050} {
		cs := make([]compactCandidate, n)
		for i := range cs {
			cs[i] = full[i*len(full)/n]
		}
		for _, budget := range []int{128 << 10, 4 << 20} {
			for _, fail := range []bool{false, true} {
				a := run(cs, budget, 0, fail, true)
				b := run(cs, budget, 3, fail, true)
				if !bytes.Equal(a.legacy, b.legacy) || len(a.cover) != len(b.cover) || len(a.log) != len(b.log) {
					t.Fatal("probe policy changed", n, budget, fail)
				}
				for i, d := range a.cover {
					if !bytes.Equal(d, b.cover[i]) {
						t.Fatal("training payload changed", i)
					}
				}
				for i, h := range a.log {
					if h != b.log[i] {
						t.Fatal("verified source call order changed", i)
					}
				}
				if a.m.legacy != b.m.legacy || a.m.cover != b.m.cover+b.m.reused {
					t.Fatal("not actual duplicate elimination")
				}
				t.Logf("MA1453 exact n=%d budget=%d fail=%t old=%d new=%d saved=%d reads=%d", n, budget, fail, a.m.legacy+a.m.cover, b.m.legacy+b.m.cover, b.m.reused, len(a.log))
			}
		}
		if testing.Short() || n != 44 && n != 256 && n != 1050 {
			continue
		}
		for p := 0; p < 5; p++ {
			for j := 0; j < 4; j++ {
				mode := (p + j) % 4
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				a := run(cs, 4<<20, mode, false, false)
				dt := time.Since(start)
				runtime.ReadMemStats(&post)
				runtime.KeepAlive(a)
				t.Logf("MA1453 timed n=%d pair=%d arm=%d ns=%d bytes=%d legacy=%d cover=%d reads_saved=%d", n, p, mode, dt.Nanoseconds(), post.TotalAlloc-pre.TotalAlloc, a.m.legacy, a.m.cover, a.m.reused)
			}
		}
	}
}
