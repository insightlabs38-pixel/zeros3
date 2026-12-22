//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func backlogLocalityRank(s *Store, c []compactCandidate) (int, error) {
	return localityOrderDigests(c, func(obs digestRootObserver) error {
		_, e := s.reachabilityScanOpts(reachOpts{digestObs: obs})
		return e
	})
}
func TestBacklogLocalityNativeWalk(t *testing.T) {
	for _, n := range []int{2000, 20000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := func(i, epoch int) []byte {
				b := make([]byte, 192)
				binary.LittleEndian.PutUint64(b, uint64(i))
				binary.LittleEndian.PutUint64(b[8:], uint64(epoch))
				for j := 16; j < len(b); j++ {
					b[j] = byte(i*31 + j*73)
				}
				return b
			}
			for i := range n {
				key := fmt.Sprintf("k/%08d", i)
				if _, e = backlogLabPut(s, "b", key, body(i, 0), "application/octet-stream"); e != nil {
					t.Fatal(e)
				}
				if i%4 == 0 {
					if _, e = backlogLabPut(s, "b", key, body(i, 1), "application/octet-stream"); e != nil {
						t.Fatal(e)
					}
				}
			}
			rr, e := s.reachabilityScan(false, nil)
			if e != nil || !rr.OK() {
				t.Fatalf("fixture reachability: %v", e)
			}
			seeds := make([]compactCandidate, rr.tbl.len())
			for i := range seeds {
				seeds[i] = compactCandidate{sum: rr.tbl.keys[i], size: rr.tbl.lens[i]}
			}
			if len(seeds) < n {
				t.Fatal("too few candidates")
			}
			expected := slices.Clone(seeds)
			w, e := localityOrder(expected, func(obs rootObserver) error { _, e := s.computeReachabilityObserved(false, obs); return e })
			if e != nil {
				t.Fatal(e)
			}
			c := slices.Clone(seeds)
			runtime.GC()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			got, e := backlogLocalityRank(s, c)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&post)
			if e != nil || got != w || !slices.Equal(c, expected) {
				t.Fatalf("ranking differs %d/%d: %v", got, w, e)
			}
			h := sha256.New()
			for _, v := range c {
				h.Write(v.sum[:])
				h.Write(binary.LittleEndian.AppendUint32(nil, v.rank))
			}
			t.Logf("roots=%d candidates=%d ranked=%d elapsed=%s allocated=%d mallocs=%d order=%x", n, len(c), got, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, h.Sum(nil))
			for i := 0; i < n; i += 233 {
				v := 0
				if i%4 == 0 {
					v = 1
				}
				_, b, e := backlogLabGet(s, "b", fmt.Sprintf("k/%08d", i))
				if e != nil || !bytes.Equal(b, body(i, v)) {
					t.Fatal("readback", i, e)
				}
			}
		})
	}
}
