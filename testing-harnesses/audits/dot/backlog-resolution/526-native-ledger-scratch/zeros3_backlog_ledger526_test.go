package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func ledger526Stock(l *packLedger, us []packUsage) {
	have := make(map[string]bool, len(us))
	for _, u := range us {
		have[u.ID] = true
	}
	for id, f := range l.m {
		if !have[id] {
			l.segs -= len(f.segs)
			delete(l.m, id)
			delete(l.dirty, id)
		}
	}
}
func ledger526IDs(n int) []packUsage {
	u := make([]packUsage, n)
	for i := range u {
		h := sha256.Sum256([]byte(fmt.Sprintf("ledger526-pack-%d", i)))
		u[i].ID = hex.EncodeToString(h[:])
	}
	return u
}
func ledger526Fixture(ids []packUsage, n int) *packLedger {
	l := &packLedger{m: make(map[string]*packFact, n), dirty: make(map[string]bool, n/3), shift: 1, born: 7, since: time.Unix(1700000000, 0), saved: time.Unix(1700000000, 0)}
	for i := 0; i < n; i++ {
		f := l.of(ids[i].ID)
		f.shift = 1
		f.blocks = 1
		f.born = uint32(i % 7)
		f.saving = float32(i%17) / 100
		f.gain = float64(i + 1)
		f.rent = float64(2*i + 1)
		f.at = time.Unix(1700000000+int64(i), 0)
		f.known = true
		if i%4 == 0 {
			f.segs = []sketchSeg{{uint64(i), 1, 1.25}, {uint64(i + 1), 1, 1.25}}
			l.segs += 2
		}
		if i%3 == 0 {
			l.dirty[ids[i].ID] = true
		}
	}
	return l
}
func ledger526Match(t *testing.T, a, b *packLedger) {
	t.Helper()
	if a.segs != b.segs || len(a.m) != len(b.m) || len(a.dirty) != len(b.dirty) || a.shift != b.shift || a.born != b.born {
		t.Fatal("ledger counters differ")
	}
	for k, f := range a.m {
		g := b.m[k]
		if g == nil || g.present || !bytes.Equal(a.frame(k, f, true), b.frame(k, g, true)) || a.dirty[k] != b.dirty[k] {
			t.Fatal("persistent fact differs", k)
		}
	}
	for k := range b.dirty {
		if !a.dirty[k] {
			t.Fatal("dirty entry differs", k)
		}
	}
}
func TestBacklogLedger526(t *testing.T) {
	ids := ledger526IDs(4000)
	a, b := ledger526Fixture(ids, 1700), ledger526Fixture(ids, 1700)
	s := &Store{maintFacts: b}
	for step, us := range [][]packUsage{ids, ids[100:2000], append(slices.Clone(ids[400:900]), ids[400:500]...), ids[700:800], nil, ids[5:20]} {
		if step == 5 {
			a.of(ids[8].ID).rent = 7
			b.of(ids[8].ID).rent = 7
		}
		ledger526Stock(a, us)
		s.packFacts(us)
		ledger526Match(t, a, b)
	}
	t.Logf("actual packFact size=%d; all churn/duplicate/empty/reappearance frame identities exact", unsafe.Sizeof(packFact{}))
}
func TestBacklogLedger526Scale(t *testing.T) {
	for _, c := range []struct{ n, facts int }{{1000, 0}, {1000, 1000}, {100000, 1000}, {100000, 95000}, {1000000, 10000}} {
		t.Run(fmt.Sprintf("%d/%d", c.n, c.facts), func(t *testing.T) {
			ids := ledger526IDs(c.n)
			us := ids[c.n/20:]
			for rep := 0; rep < 3; rep++ {
				for _, newPath := range []bool{rep%2 == 1, rep%2 == 0} {
					l := ledger526Fixture(ids, c.facts)
					s := &Store{maintFacts: l}
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at := time.Now()
					if newPath {
						s.packFacts(us)
					} else {
						ledger526Stock(l, us)
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&after)
					want := max(c.facts-c.n/20, 0)
					if len(l.m) != want {
						t.Fatal("exact survivors", len(l.m), want)
					}
					t.Logf("n=%d facts=%d rep=%d candidate=%v remain=%d alloc=%d malloc=%d wall=%s", c.n, c.facts, rep, newPath, len(l.m), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, elapsed)
				}
			}
		})
	}
}
