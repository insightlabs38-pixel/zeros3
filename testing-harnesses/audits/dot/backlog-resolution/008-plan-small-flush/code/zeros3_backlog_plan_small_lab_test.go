//go:build backloglab

package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func backlogPlanPayload(seed byte) []byte {
	raw := make([]byte, 200)
	for i := range raw {
		raw[i] = byte(i*37+i/13) ^ seed
	}
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, flate.BestSpeed)
	if e != nil {
		panic(e)
	}
	if _, e = w.Write(raw); e != nil {
		panic(e)
	}
	if e = w.Close(); e != nil {
		panic(e)
	}
	return b.Bytes()
}
func backlogPlanName(i int) string {
	var k [32]byte
	binary.LittleEndian.PutUint64(k[:], uint64(i))
	return rgPlanName('E', k)
}
func TestBacklogPlanSmallFlush(t *testing.T) {
	for _, c := range []struct{ n, change int }{{10000, 100}, {100000, 1000}, {100000, 75000}} {
		t.Run(fmt.Sprintf("%d-%d", c.n, c.change), func(t *testing.T) {
			dir := t.TempDir()
			old, next := backlogPlanPayload(7), backlogPlanPayload(31)
			a := &rgPlanCache{dir: dir, small: map[string]*rgSmallEnt{}, gone: map[string]bool{}}
			for i := 0; i < c.n; i++ {
				a.setSmall(backlogPlanName(i), &rgSmallEnt{payload: old, fresh: true})
			}
			a.flushSmall()
			q := &rgPlanCache{dir: dir}
			q.loadSmall()
			if len(q.small) != c.n || len(q.segs) != 1 {
				t.Fatalf("fixture entries %d segments %d", len(q.small), len(q.segs))
			}
			for i := 0; i < c.change; i++ {
				if i%5 == 0 {
					q.dropSmall(backlogPlanName(i))
				} else {
					q.setSmall(backlogPlanName(i), &rgSmallEnt{payload: next, fresh: true})
				}
			}
			runtime.GC()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			q.flushSmall()
			duration := time.Since(start)
			runtime.ReadMemStats(&post)
			last, e := os.ReadFile(q.segs[len(q.segs)-1])
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(last)
			t.Logf("entries=%d changed=%d elapsed=%s allocated=%d mallocs=%d new-bytes=%d segments=%d newest=%x", c.n, c.change, duration, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, len(last), len(q.segs), h)
			r := &rgPlanCache{dir: dir}
			r.loadSmall()
			removed := 0
			for i := 0; i < c.n; i++ {
				actual := r.small[backlogPlanName(i)]
				if i < c.change && i%5 == 0 {
					removed++
					if actual != nil {
						t.Fatal("tombstone not applied", i)
					}
					continue
				}
				want := old
				if i < c.change {
					want = next
				}
				if actual == nil || !bytes.Equal(actual.payload, want) {
					t.Fatal("row mismatch", i)
				}
			}
			if len(r.small) != c.n-removed || r.st.Corrupt != 0 {
				t.Fatalf("reload %d corrupt %d", len(r.small), r.st.Corrupt)
			}
		})
	}
}
