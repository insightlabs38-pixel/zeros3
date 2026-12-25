package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ledger535Stock(l *packLedger, rents bool) []byte {
	var add []byte
	for _, id := range slices.Sorted(maps.Keys(l.m)) {
		if f := l.m[id]; l.dirty[id] {
			add = append(add, l.frame(id, f, true)...)
		} else if rents && f.gain > 0 && !f.at.IsZero() {
			add = append(add, l.frame(id, f, false)...)
		}
	}
	return add
}
func ledger535Make(n, dirty int) *packLedger {
	l := &packLedger{m: make(map[string]*packFact, n), dirty: map[string]bool{}, shift: 1, born: 5, saved: time.Unix(1700000000, 0), since: time.Unix(1700000000, 0)}
	for i := range n {
		h := sha256.Sum256([]byte(fmt.Sprintf("ledger535-%d", i)))
		id := hex.EncodeToString(h[:])
		f := l.of(id)
		f.shift = 1
		f.born = uint32(i % 5)
		f.blocks = 1
		f.saving = .15
		f.at = time.Unix(1700000000+int64(i), 0)
		f.rent = float64(i + 1)
		if i%5 == 0 {
			f.gain = float64(i + 1)
		}
		if i%11 == 0 {
			f.segs = []sketchSeg{{uint64(i), 1, 1.25}}
			l.segs++
		}
		if i < dirty {
			l.dirty[id] = true
		}
	}
	return l
}
func TestBacklogLedger535Frames(t *testing.T) {
	for _, n := range []int{0, 1, 16, 4096} {
		for _, d := range []int{0, 1, 10, n} {
			l := ledger535Make(n, d)
			// Entries absent from inventory or explicitly false are ignored by stock.
			l.dirty["not-an-inventory-key"] = true
			for id := range l.m {
				if !l.dirty[id] {
					l.dirty[id] = false
					break
				}
			}
			for _, rents := range []bool{false, true} {
				a, b := ledger535Stock(l, rents), l.pendingFrames(rents)
				if !bytes.Equal(a, b) {
					t.Fatalf("frame bytes differ n=%d dirty=%d rents=%v", n, d, rents)
				}
			}
		}
	}
}
func TestBacklogLedger535Persist(t *testing.T) {
	old := maintNow
	defer func() { maintNow = old }()
	now := time.Unix(1700000000, 0)
	maintNow = func() time.Time { return now }
	root := t.TempDir()
	l := ledger535Make(512, 512)
	l.save(root)
	path := filepath.Join(root, rgPlanCacheDir, packFactsFile)
	start, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	for step := 0; step < 4; step++ {
		if step == 2 {
			now = now.Add(25 * time.Hour)
		}
		for i, id := range slices.Sorted(maps.Keys(l.m)) {
			if i >= step+1 {
				break
			}
			f := l.m[id]
			f.rent += 17
			f.at = now
			l.dirty[id] = true
		}
		want := append(bytes.Clone(start), ledger535Stock(l, now.Sub(l.saved) >= 24*time.Hour)...)
		l.save(root)
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatalf("exact native append step=%d bytes=%d expected=%d err=%v", step, len(got), len(want), e)
		}
		r := &packLedger{m: map[string]*packFact{}, dirty: map[string]bool{}}
		r.load(path)
		if len(r.m) != len(l.m) || r.segs != l.segs {
			t.Fatal("ledger reload counters")
		}
		for id, f := range l.m {
			if g := r.m[id]; g == nil || !bytes.Equal(l.frame(id, f, true), r.frame(id, g, true)) {
				t.Fatal("full frame after actual reload", id)
			}
		}
		start = got
	}
}
func TestBacklogLedger535Scale(t *testing.T) {
	for _, c := range []struct{ n, dirty int }{{1000, 1}, {100000, 1}, {100000, 100}, {100000, 10000}, {100000, 50000}, {100000, 75000}, {100000, 100000}} {
		t.Run(fmt.Sprintf("%d/%d", c.n, c.dirty), func(t *testing.T) {
			l := ledger535Make(c.n, c.dirty)
			want := sha256.Sum256(ledger535Stock(l, false))
			for rep := 0; rep < 3; rep++ {
				for _, newPath := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at := time.Now()
					var b []byte
					if newPath {
						b = l.pendingFrames(false)
					} else {
						b = ledger535Stock(l, false)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&after)
					if sha256.Sum256(b) != want {
						t.Fatal("exact order/frame digest")
					}
					t.Logf("n=%d dirty=%d rep=%d candidate=%v bytes=%d alloc=%d malloc=%d wall=%s", c.n, c.dirty, rep, newPath, len(b), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, wall)
				}
			}
		})
	}
}
