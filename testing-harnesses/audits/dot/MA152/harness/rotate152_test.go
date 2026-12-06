package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA152RotatePlans(t *testing.T) {
	for _, c := range []shape152{{"noise", 33}, {"noise", 512}, {"noise", 8192}, {"blocked", 96}, {"compressible", 2048}} {
		s, st, i, tg := makePlan152(t, c)
		for _, compress := range []bool{false, true} {
			o := rebalanceOptions{Compress: compress}
			for rep := range 10 {
				for j := range 2 {
					fuse := (rep+j)%2 == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					n := 8
					ns := time.Now()
					var action string
					for range n {
						if !fuse {
							x, e := s.classifyPack(st, i, tg, nil)
							if e != nil {
								t.Fatal(e)
							}
							action, _ = s.rebalanceAction(st.packs[i], x, o)
						} else {
							_, x, _, e := s.classifyRebalancePack152(st, i, tg, nil, o)
							if e != nil {
								t.Fatal(e)
							}
							action = x
						}
					}
					us := time.Since(ns).Nanoseconds()
					runtime.ReadMemStats(&b)
					fmt.Printf("ROT152\t%s\t%d\t%t\t%d\t%t\t%d\t%d\t%d\t%d\t%s\n", c.label, c.n, compress, rep, fuse, n, us, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, action)
				}
			}
		}
		s.Close()
	}
}
