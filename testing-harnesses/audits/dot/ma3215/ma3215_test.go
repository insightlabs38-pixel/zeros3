package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma3215Fixture(t *testing.T, l *authLab, n int, damage string) manifestV1 {
	t.Helper()
	var all []byte
	ps := make([]authPiece, 0, n)
	batch := l.s.newCASBatch()
	defer batch.Abort()
	for i := 0; i < n; i++ {
		// Intentionally repeat a digest at adjacent positions. The point proof
		// must check every declared extent, not unique digests only.
		slab := bytes.Repeat([]byte(fmt.Sprintf("%d:%d:%s/", n, i/2, damage)), 83)
		digest, e := batch.Add(slab)
		mustOK(t, e)
		all = append(all, slab...)
		ps = append(ps, authPiece{digest, int64(len(slab))})
	}
	mustOK(t, batch.Flush())
	key := fmt.Sprintf("n%d/%s", n, damage)
	l.put(key, all)
	mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(all), Size: int64(len(all)), Gen: 1, Form: authFormPin, Pieces: ps}))
	// Publish a real, originally healthy pin first. Publisher verification
	// must never be bypassed merely to create an invalid proof fixture.
	switch damage {
	case "missing":
		sum := ps[n-1].SHA
		if _, packed := l.s.packLookup(sum); packed {
			t.Fatal("fixture must stay loose")
		}
		mustOK(t, os.Remove(l.s.chunkPath(sum)))
	case "wrong-physical-length":
		sum := ps[0].SHA
		if _, packed := l.s.packLookup(sum); packed {
			t.Fatal("fixture must stay loose")
		}
		mustOK(t, os.Truncate(l.s.chunkPath(sum), ps[0].Len-1))
	}
	m := l.man(key)
	if damage == "wrong-manifest-length" {
		m.TotalLength++
	}
	return m
}

func TestMA3215FailureParity(t *testing.T) {
	authEachLayout(t, func(t *testing.T) {
		l := newAuthLab(t)
		defer ma3213Direct.Store(false)
		for _, d := range []string{"missing", "wrong-physical-length", "wrong-manifest-length"} {
			m := ma3215Fixture(t, l, 3, d)
			ma3213Direct.Store(false)
			a, x := l.s.authAvailable(m)
			ma3213Direct.Store(true)
			b, y := l.s.authAvailable(m)
			if !a || !b || x == nil || y == nil || x.Error() != y.Error() {
				t.Fatalf("%s: %v/%v vs %v/%v", d, a, x, b, y)
			}
		}
	})
}

func TestMA3215ThresholdTrace(t *testing.T) {
	authEachLayout(t, func(t *testing.T) {
		l := newAuthLab(t)
		defer ma3213Direct.Store(false)
		for _, n := range []int{1, 3, 8, 16, 17} {
			m := ma3215Fixture(t, l, n, "valid")
			for round, order := range [][]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {0, 2, 1}, {1, 0, 2}, {2, 1, 0}} {
				for _, arm := range order {
					ma3213Direct.Store(arm == 1)
					ma3213FastUses.Store(0)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					c := fb13CPU()
					for i := 0; i < 120; i++ {
						ok, e := l.s.authAvailable(m)
						if !ok || e != nil {
							t.Fatal(ok, e)
						}
					}
					cpu, elapsed := fb13CPU()-c, time.Since(start)
					runtime.ReadMemStats(&b)
					want := int64(0)
					if arm == 1 && n <= 16 {
						want = 120
					}
					if ma3213FastUses.Load() != want {
						t.Fatal("guard not exercised", n, arm)
					}
					t.Logf("MA3215_RESULT corpus=%s-%d round=%d arm=%d alloc=%d cpu_ns=%d elapsed_ns=%d pieces=%d exact=120", t.Name(), n, round, arm, b.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), elapsed.Nanoseconds(), n)
				}
			}
		}
	})
}
