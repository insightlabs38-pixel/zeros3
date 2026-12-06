package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA150RotatingLanes(t *testing.T) {
	modes := slices.Clone(builders150)
	modes = append(modes, struct {
		name string
		f    builder150
	}{"skip", buildSidecar150noDict})
	for _, shape := range []string{"short", "raw", "blocked", "mixed", "long"} {
		pk := make150(t, shape, 128)
		f, e := os.Open(pk.path)
		if e != nil {
			t.Fatal(e)
		}
		pack, e := os.ReadFile(pk.path)
		if e != nil {
			t.Fatal(e)
		}
		want, e := buildSidecar150base(f, pk.size, pk.id, 516)
		if e != nil {
			t.Fatal(e)
		}
		for j := 0; j < 12; j++ {
			var f0 io.ReaderAt = f
			location := "file"
			if j%2 == 0 {
				f0 = bytes.NewReader(pack)
				location = "memory"
			}
			for k := range modes {
				v := modes[(k+j/2+(j%2)*3)%len(modes)]
				n := 4
				if shape == "short" {
					n = 48
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				var got []byte
				for range n {
					got, e = v.f(f0, pk.size, pk.id, 516)
					if e != nil {
						t.Fatal(e)
					}
				}
				ns := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&b)
				if !bytes.Equal(want, got) || (want == nil) != (got == nil) {
					t.Fatal("rotation changed the wire", v.name)
				}
				fmt.Printf("ROT150\t%s\t%s\t%d\t%s\t%d\t%d\t%d\t%d\n", shape, location, j, v.name, n, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		f.Close()
	}
}
