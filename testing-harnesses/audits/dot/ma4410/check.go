package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"runtime"
	"syscall"
	"testing"
)

func key4410(i int) (x [32]byte) { binary.BigEndian.PutUint64(x[:], uint64(i)); return }
func cpu4410(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA4410SparseOrdinal(t *testing.T) {
	for _, k := range []struct{ n, width, repeat int }{
		{8192, 5, 2048}, {65536, 5, 2048}, {262144, 5, 2048}, {65536, 4096, 32}, {65536, 65535, 4},
	} {
		t.Run(fmt.Sprintf("%d-%d", k.n, k.width), func(t *testing.T) {
			a := &authReachCtx{closure: make(map[[32]byte]authFold, k.n)}
			for i := range k.n {
				f := authFold{ord: (i * 65537) % k.n}
				if i < k.width {
					f.own = []chunkRef{{Length: int64(i + 1)}}
					for _, j := range []int{2*i + 1, 2*i + 2, 4*i + 3} {
						if j < k.width {
							f.bases = append(f.bases, xdBaseRef{SHA: key4410(j)})
						}
					}
				}
				a.closure[key4410(i)] = f
			}
			var w []int64
			a.fold(key4410(0), func(ref []chunkRef) { w = append(w, ref[0].Length) }, map[[32]byte]bool{})
			funcs := []func([32]byte, func([]chunkRef)){
				func(k [32]byte, obs func([]chunkRef)) { a.fold(k, obs, map[[32]byte]bool{}) }, a.foldOrdinal, a.foldSparseOrdinal,
			}
			for i := range 30 {
				for arm := range 3 {
					var z []int64
					f := func(ref []chunkRef) { z = append(z, ref[0].Length) }
					funcs[arm](key4410(0), f)
					if !reflect.DeepEqual(w, z) {
						t.Fatal("callback order changed", i, arm)
					}
					if len(a.refoldSparseBits) > 16384 || len(a.refoldTouched) > 16384 {
						t.Fatal("bound exceeded")
					}
					for _, v := range a.refoldSparseBits {
						if arm == 2 && v != 0 {
							t.Fatal("sparse scratch leaked")
						}
					}
				}
			}
			for r := range 5 {
				for i := range 3 {
					mode := (r + i) % 3
					var g, h runtime.MemStats
					runtime.ReadMemStats(&g)
					start := cpu4410(t)
					count := 0
					for range k.repeat {
						funcs[mode](key4410(0), func(q []chunkRef) { count += len(q) })
					}
					ns := cpu4410(t) - start
					runtime.ReadMemStats(&h)
					if count != k.repeat*len(w) {
						t.Fatal("callback count mismatch")
					}
					t.Logf("MA4410 roster=%d visits=%d round=%d mode=%d alloc=%d cpu_ns=%d", k.n, k.width, r, mode, h.TotalAlloc-g.TotalAlloc, ns)
				}
			}
		})
	}
}
