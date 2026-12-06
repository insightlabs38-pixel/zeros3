package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA154RotatingCodec(t *testing.T) {
	pick := []mode154{}
	for _, v := range variants154 {
		if v.name == "base" || v.name == "all" || v.name == "front" || v.name == "front-proof" {
			pick = append(pick, v)
		}
	}
	if len(pick) != 4 {
		t.Fatal("not all codec controls available")
	}
	for _, r := range shapes154(false) {
		c0 := new154()
		ref, k := c0.encode(r.data)
		known := bytes.Clone(ref)
		hot := make([]*packCompressor, len(pick))
		for i, v := range pick {
			c := new154()
			_, _ = v.f(c, b5Text(7911, 128<<10))
			hot[i] = c
		}
		for rep := range 8 {
			for _, warm := range []bool{true, false} {
				for j := range pick {
					i := (rep + j) % len(pick)
					v := pick[i]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					n := 8
					if r.name == "good" || r.name == "near-uniform" {
						n = 1
					}
					c := hot[i]
					var got []byte
					var k0 byte
					t0 := time.Now()
					for range n {
						if !warm {
							c = new154()
						}
						got, k0 = v.f(c, r.data)
					}
					ns := time.Since(t0).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !bytes.Equal(got, known) || k0 != k {
						t.Fatal("output differs in rotation", r.name, v.name)
					}
					fmt.Printf("ROT154\t%s\t%t\t%d\t%s\t%d\t%d\t%d\t%d\n", r.name, warm, rep, v.name, n, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
	}
}
