package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestReplicaLinearReference1904(t *testing.T) {
	rng := rand.New(rand.NewPCG(21, 1904))
	mk := func(n, mode int) *CaptureHistory {
		h := &CaptureHistory{Series: "reference", StoreID: fmt.Sprint(mode), Name: "local"}
		for i := 0; i < n; i++ {
			g := uint64(i + 1)
			if mode == 1 && i%7 == 0 {
				continue
			}
			if mode == 2 {
				g += 33
			}
			sum := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("capture %d", g))))
			if mode == 3 && i%41 == 0 {
				sum = "sampled-other-commitment"
			}
			h.Generations = append(h.Generations, CaptureGeneration{g, sum, time.Unix(int64(g)*60, 0)})
		}
		return h
	}
	for k := 0; k < 1500; k++ {
		a, b := mk(rng.IntN(1024), rng.IntN(4)), mk(rng.IntN(1024), rng.IntN(4))
		if k%5 == 0 && len(a.Generations) > 2 {
			a.Generations[0], a.Generations[1] = a.Generations[1], a.Generations[0]
		}
		if k%7 == 0 && len(b.Generations) > 2 {
			b.Generations[1] = b.Generations[0]
		}
		x, y := compareReplica(a, b), linearReplica(a, b)
		if !reflect.DeepEqual(x, y) {
			t.Fatal("reference differs", k, x, y)
		}
	}
	cpu := func() int64 {
		var u syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
		return u.Utime.Nano() + u.Stime.Nano()
	}
	for _, n := range []int{128, 1024, 16384, 131072} {
		for _, mode := range []int{0, 1, 2, 3} {
			a, b := mk(n, 0), mk(n, mode)
			if mode == 0 {
				b.Generations = b.Generations[:len(b.Generations)*3/4]
			}
			want := compareReplica(a, b)
			for p := 0; p < 5; p++ {
				for arm := 0; arm < 2; arm++ {
					old := (p+arm)%2 == 0
					run := linearReplica
					if old {
						run = compareReplica
					}
					runtime.GC()
					var m, z runtime.MemStats
					runtime.ReadMemStats(&m)
					c := cpu()
					start := time.Now()
					repeat := max(1, 131072/n)
					for k := 0; k < repeat; k++ {
						got := run(a, b)
						if !reflect.DeepEqual(got, want) {
							t.Fatal("result")
						}
					}
					runtime.ReadMemStats(&z)
					t.Logf("size=%d mode=%d pair=%d old=%t repeats=%d wall=%d cpu=%d alloc=%d", n, mode, p, old, repeat, time.Since(start).Nanoseconds(), cpu()-c, z.TotalAlloc-m.TotalAlloc)
				}
			}
		}
	}
}
