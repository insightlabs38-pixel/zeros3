package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func lr476Scan(s *Store, want map[[32]byte]bool, mode int) (map[[32]byte]uint32, int, error) {
	s.mu.Lock()
	g := s.ns.gen
	v, release, e := s.nsObjectView("")
	s.mu.Unlock()
	if e != nil {
		return nil, 0, e
	}
	defer release()
	size := len(want)
	if mode == 0 {
		size = 0
	}
	out := make(map[[32]byte]uint32, size)
	var scratch [96]byte
	var seen uint32
	packed := 0
	for v.next() {
		seen++
		var sum [32]byte
		if v.from < 0 {
			packed++
		}
		if mode == 2 && v.from < 0 && g != nil {
			_, sum, e = objectRoot(v.payload, scratch[:0], g.strs)
		} else {
			var x *objectEntry
			x, e = v.value()
			if e == nil {
				sum = x.manifestSHA256
			}
		}
		if e != nil {
			return nil, 0, e
		}
		if mode == 0 || want[sum] {
			if _, ok := out[sum]; !ok {
				out[sum] = seen
			}
		}
	}
	return out, packed, v.err
}

func TestLR476RankScan(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, n := range []int{8192, 32768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range n {
				k := fmt.Sprintf("tenant/%07d", i)
				_, e = s.PutObject("b", k, []byte("same fixture body"), "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			for _, overlay := range []bool{false, true} {
				if overlay {
					for i := 0; i < n; i += 113 {
						k := fmt.Sprintf("tenant/%07d", i)
						_, e = s.PutObject("b", k, []byte("new overlay body"), "text/plain", nil)
						mustOK(t, e)
					}
				}
				keep := make(map[[32]byte]bool, 1024)
				for i := 0; i < n; i += n / 1024 {
					k := fmt.Sprintf("tenant/%07d", i)
					x, e := s.lookupObject("b", k)
					mustOK(t, e)
					keep[x.manifestSHA256] = true
				}
				base, packed, e := lr476Scan(s, keep, 0)
				mustOK(t, e)
				if len(base) != n || len(keep) != 1024 || packed < n/2 {
					t.Fatal("fixture did not produce persisted namespace ranks", len(base), packed, len(keep))
				}
				for pair := range 7 {
					for slot := range 3 {
						mode := (pair + slot) % 3
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						out, p, e := lr476Scan(s, keep, mode)
						dt := time.Since(start)
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						expected := len(keep)
						if mode == 0 {
							expected = len(base)
						}
						if p != packed || len(out) != expected {
							t.Fatal("rank count changed", p, len(out))
						}
						for k, r := range out {
							if base[k] != r {
								t.Fatal("rank changed", r, base[k])
							}
							if mode != 0 && !keep[k] {
								t.Fatal("noncandidate was retained")
							}
						}
						t.Logf("LR476 keys=%d overlay=%t packed=%d mode=%d pair=%d output=%d ns=%d alloc=%d", n, overlay, p, mode, pair, len(out), dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
