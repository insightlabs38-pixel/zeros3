package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA447NativeReplayTableCosts(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ family, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		t.Run(row.family, func(t *testing.T) {
			a, b := lr222Read(t, root, row.a, row.ha), lr222Read(t, root, row.b, row.hb)
			x := lr232Compile(t, a, b, lr232Fixed(len(a), 32<<10))
			for _, w := range []int{4096, 65536, len(b)} {
				for k := range 5 {
					g := rand.New(rand.NewSource(int64(44701 + k)))
					count := 40
					if w == len(b) {
						count = 8
					}
					sum := int64(0)
					hist := make([]int64, count)
					var begin, end runtime.MemStats
					runtime.ReadMemStats(&begin)
					for i := range count {
						o := 0
						if w < len(b) {
							o = g.Intn(len(b) - w)
						}
						now := time.Now()
						data, n, e := x.plan.readMembersContext(nil, o, w, len(x.recipe), func(_ int, h [32]byte) ([]byte, error) { return x.get(h) })
						hist[i] = time.Since(now).Nanoseconds()
						if e != nil || !bytes.Equal(data, b[o:o+w]) {
							t.Fatal("replayed output differs", e)
						}
						sum += n
					}
					runtime.ReadMemStats(&end)
					slices.Sort(hist)
					df0Log(t, "MA447", map[string]any{"family": row.family, "range": w, "pass": k, "ops": count, "work_B": sum, "B_op": (end.TotalAlloc - begin.TotalAlloc) / uint64(count), "allocs_op": float64(end.Mallocs-begin.Mallocs) / float64(count), "p50_ns": hist[count/2], "input": sha256.Sum256(a)})
				}
			}
		})
	}
}
