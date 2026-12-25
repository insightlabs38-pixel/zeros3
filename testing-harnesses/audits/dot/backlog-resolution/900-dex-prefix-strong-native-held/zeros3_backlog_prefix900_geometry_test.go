package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogPrefixGeometry900(t *testing.T) {
	for _, n := range []int{0, 1, 8, 128, 1024, 16384, 131072} {
		for _, kind := range []int{0, 1, 2, 3} {
			for _, k := range []int{1, 2, 3, 4} {
				if n > 16384 && k < 3 {
					continue
				}
				ids := make([]repIXIdentity, n)
				for i := range ids {
					var z [8]byte
					binary.LittleEndian.PutUint64(z[:], uint64(i))
					ids[i] = sha256.Sum256(z[:])
					if kind == 1 {
						for j := 0; j < k; j++ {
							ids[i][j] = 77
						}
					}
					if i > 0 && ((kind == 2 && i%5 == 0) || (kind == 3 && i > 2048 && i%5 == 0)) {
						ids[i] = ids[i-1]
					}
				}
				old := repIXNewPrefixIndexSorted(ids, k)
				next := repIXNewDXPrefixIndex(ids, k)
				shared := repIXNewPrefixIndex(ids, k)
				if shared.prefixes != nil || !slices.Equal(shared.widths, old.widths) {
					t.Fatal("ordinary shared/CLR path must remain sorted")
				}
				if !slices.Equal(old.widths, next.widths) || old.Collisions() != next.Collisions() {
					t.Fatal("exact prefix geometry", n, kind, k)
				}
				if n < 1024 || k == 1 || kind == 1 || kind == 2 && n >= 1024 || kind == 3 && n >= 16384 {
					if next.prefixes != nil {
						t.Fatal("expected stock dense/small fallback", n, kind, k)
					}
				}
				if n >= 16384 && k >= 3 && kind == 0 && next.prefixes == nil {
					t.Fatal("sparse path not exercised", n, k)
				}
				compare := func(b []byte) {
					u, a, e := old.Get(b)
					v, c, f := next.Get(b)
					if u != v || !bytes.Equal(a, c) || (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) {
						t.Fatal("exact get", n, kind, k, u, v, e, f)
					}
				}
				for i := range ids {
					a, e := old.Put(nil, uint32(i))
					b, f := next.Put(nil, uint32(i))
					if !bytes.Equal(a, b) || (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) {
						t.Fatal("exact put", n, kind, k)
					}
					if i%max(1, n/64) == 0 {
						for l := 0; l <= len(a); l++ {
							compare(a[:l])
						}
						var q [4]byte
						binary.LittleEndian.PutUint32(q[:], uint32(i+514313))
						compare(q[:])
					}
				}
				old, next, shared = nil, nil, nil
				if n == 1024 || n == 131072 {
					for mode := 0; mode < 2; mode++ {
						runtime.GC()
						var a, b, c runtime.MemStats
						runtime.ReadMemStats(&a)
						at, cpu := time.Now(), cpu897()
						var p *repIXPrefixIndex
						if mode == 0 {
							p = repIXNewPrefixIndexSorted(ids, k)
						} else {
							p = repIXNewDXPrefixIndex(ids, k)
						}
						wall, used := time.Since(at), cpu897()-cpu
						runtime.ReadMemStats(&b)
						runtime.GC()
						runtime.ReadMemStats(&c)
						runtime.KeepAlive(p)
						t.Logf("geometry900 n=%d kind=%d k=%d mode=%d sparse=%t alloc=%d heapdelta=%d cpu=%s wall=%s", n, kind, k, mode, p.prefixes != nil, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc), used, wall)
					}
				}
			}
		}
	}
}
