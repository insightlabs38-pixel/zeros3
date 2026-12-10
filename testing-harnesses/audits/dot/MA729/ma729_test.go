package main

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Word-bounded MA726 comparator, kept separate from incumbent production source.
func ma729Word(b []byte, s string) int {
	n := min(len(b), len(s))
	i := 0
	if n >= 24 && b[0] == s[0] {
		for ; i+8 <= n; i += 8 {
			x, y := binary.BigEndian.Uint64(b[i:]), binary.BigEndian.Uint64([]byte(s[i:i+8]))
			if x < y {
				return -1
			}
			if x > y {
				return 1
			}
		}
	}
	for ; i < n; i++ {
		if b[i] < s[i] {
			return -1
		}
		if b[i] > s[i] {
			return 1
		}
	}
	if len(b) < len(s) {
		return -1
	}
	if len(b) > len(s) {
		return 1
	}
	return 0
}
func ma729CompareAt(b []byte, s string, i int) (int, int) {
	n := min(len(b), len(s))
	for ; i+8 <= n; i += 8 {
		x, y := binary.BigEndian.Uint64(b[i:]), binary.BigEndian.Uint64([]byte(s[i:i+8]))
		if d := x ^ y; d != 0 {
			j := i + bits.LeadingZeros64(d)/8
			if x < y {
				return -1, j
			}
			return 1, j
		}
	}
	for ; i < n; i++ {
		if b[i] < s[i] {
			return -1, i
		}
		if b[i] > s[i] {
			return 1, i
		}
	}
	if len(b) < len(s) {
		return -1, i
	}
	if len(b) > len(s) {
		return 1, i
	}
	return 0, i
}
func ma729Search(p nsPage, key string, which int) (int, error) {
	if which == 0 {
		return p.startFor(key)
	}
	lo, hi := 0, len(p.restarts)/4
	lc, rc := 0, 0
	lcp := which == 2 && hi >= 4 && len(key) >= 24
	for lo < hi {
		mid := (lo + hi) / 2
		k, e := p.restartKey(mid)
		if e != nil {
			return 0, e
		}
		c, n := 0, 0
		if lcp {
			c, n = ma729CompareAt(k, key, min(lc, rc))
		} else {
			c = ma729Word(k, key)
		}
		if c <= 0 {
			lo, lc = mid+1, n
		} else {
			hi, rc = mid, n
		}
	}
	return p.restart(max(lo-1, 0)), nil
}
func ma729Stats(p nsPage, key string) (int, int, int) {
	lo, hi := 0, len(p.restarts)/4
	lc, rc, pivots, reuse, bytes := 0, 0, 0, 0, 0
	for lo < hi {
		mid := (lo + hi) / 2
		k, e := p.restartKey(mid)
		if e != nil {
			panic(e)
		}
		skip := min(lc, rc)
		c, n := ma729CompareAt(k, key, skip)
		if n < skip || c != nsCmpBS(k, key) {
			panic("invalid prefix bound")
		}
		if c <= 0 {
			lo, lc = mid+1, n
		} else {
			hi, rc = mid, n
		}
		pivots++
		reuse += skip
		bytes += n
	}
	return pivots, reuse, bytes
}
func TestMA729RestartPrefixes(t *testing.T) {
	path := os.Getenv("MA729_NAMES")
	if path == "" {
		t.Skip("set MA729_NAMES")
	}
	b, e := os.ReadFile(path)
	mustOK(t, e)
	groups := map[string][]string{}
	for _, key := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		p, _, _ := strings.Cut(key, "/")
		groups[p] = append(groups[p], key)
	}
	for i := range 1440 {
		groups["s"] = append(groups["s"], fmt.Sprintf("s/%04d", i))
		groups["l"] = append(groups["l"], fmt.Sprintf("l/%s/%04d", strings.Repeat("p", 160), i))
	}
	cohorts := []string{"go", "z", "s", "l"}
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	for _, g := range cohorts {
		if len(groups[g]) != 1440 {
			t.Fatal("cohort size")
		}
		for _, key := range groups[g] {
			_, e = w.PutObject("b", key, []byte("content"), "", nil)
			mustOK(t, e)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	r, e := openStore(root, false, true)
	mustOK(t, e)
	defer r.Close()
	tab := r.ns.obj
	if tab == nil || tab.pages() < 2 {
		t.Fatal("not a real page-backed checkpoint")
	}
	pages := make([]nsPage, tab.pages())
	for i := range pages {
		raw, e := tab.page(i)
		mustOK(t, e)
		pages[i], e = nsParsePage(raw)
		mustOK(t, e)
	}
	type probe struct {
		p   nsPage
		k   string
		off int
	}
	for _, g := range cohorts {
		queries := []string{"b\x00" + g, "b\x00" + g + "\xff"}
		for _, k := range groups[g] {
			queries = append(queries, nsKey("b", k), nsKey("b", k+"!"))
		}
		probes := make([]probe, 0, len(queries))
		pp, rr, bb, n := 0, 0, 0, 0
		for _, key := range queries {
			p := pages[tab.pageFor(key)]
			want, e := p.startFor(key)
			mustOK(t, e)
			for which := 1; which <= 2; which++ {
				out, e := ma729Search(p, key, which)
				mustOK(t, e)
				if out != want {
					t.Fatalf("restart mismatch %q, %d != %d", key, out, want)
				}
			}
			q, x, y := ma729Stats(p, key)
			pp += q
			rr += x
			bb += y
			if len(key) >= 24 && len(p.restarts) >= 16 {
				n++
			}
			probes = append(probes, probe{p, key, want})
		}
		t.Logf("MA729 profile cohort=%s pages=%d queries=%d enabled=%d probes=%d reused=%d matched=%d", g, len(pages), len(probes), n, pp, rr, bb)
		for round := range 7 {
			for slot := range 3 {
				arm := (round + slot) % 3
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start, c0 := time.Now(), df61CPU()
				m := 0
				for run := range 96 {
					for i := range len(probes) {
						x := probes[(i*271+run*31+round*11)%len(probes)]
						off, e := ma729Search(x.p, x.k, arm)
						if e != nil || off != x.off {
							t.Fatal("timed difference")
						}
						m += off
					}
				}
				wall, cpu := time.Since(start), df61CPU()-c0
				runtime.ReadMemStats(&b)
				t.Logf("MA729 matrix cohort=%s arm=%d round=%d slot=%d cpu_us=%d wall_us=%d alloc_B=%d sum=%d", g, arm, round, slot, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, m)
			}
		}
	}
}
