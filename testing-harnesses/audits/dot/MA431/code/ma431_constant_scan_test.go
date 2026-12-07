package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"testing"
)

func TestMA431ExactConstantRuns(t *testing.T) {
	r := rand.New(rand.NewSource(431))
	for id := 0; id < 8000; id++ {
		n := r.Intn(8192)
		b := make([]byte, n)
		_, _ = r.Read(b)
		for range 3 {
			a := r.Intn(n + 1)
			z := r.Intn(n-a+1) + a
			fill := byte(r.Intn(256))
			if id%3 == 0 {
				fill = 0
			}
			if id%5 == 0 {
				fill = 255
			}
			for k := a; k < z; k++ {
				b[k] = fill
			}
		}
		a := r.Intn(n + 1)
		z := r.Intn(n-a+1) + a
		h := r.Uint64()
		for _, m := range []uint64{cdcMaskS, cdcMaskL, 0, 1<<18 - 1, ^uint64(0)} {
			p, x := cdcScan4(b, a, z, h, m)
			q, y := cdcScan(b, a, z, h, m)
			if p != q || x != y {
				t.Fatal(id, a, z, h, m, p, q, x, y)
			}
		}
	}
	for fill := 0; fill < 256; fill++ {
		b := bytes.Repeat([]byte{byte(fill)}, cdcMaxChunkSize)
		for _, n := range []int{1, 63, 64, 65, 1023, 1024, 1025, 16383, 65535, 131073, cdcMaxChunkSize} {
			m := uint64(cdcMaskS)
			p, x := cdcScan4(b, 0, n, 0, m)
			q, y := cdcScan(b, 0, n, 0, m)
			if p != q || x != y {
				t.Fatal(fill, n, p, q, x, y)
			}
		}
	}
}
func BenchmarkMA431ConstantRuns(b *testing.B) {
	r := rand.New(rand.NewSource(431))
	random := make([]byte, cdcMaxChunkSize)
	_, _ = r.Read(random)
	sparse := bytes.Clone(random)
	for i := 0; i < len(sparse); i += 4096 {
		clear(sparse[i+896 : i+4096])
	}
	cases := []struct {
		name string
		data []byte
	}{{"random", random}, {"sparse", sparse}, {"zero", make([]byte, len(random))}, {"one", bytes.Repeat([]byte{255}, len(random))}}
	for _, v := range cases {
		for new := range 2 {
			b.Run(fmt.Sprintf("%s/candidate%d", v.name, new), func(b *testing.B) {
				scan := cdcScan4
				if new != 0 {
					scan = cdcScan
				}
				p, _ := scan(v.data, 0, len(v.data), 3167, cdcMaskS)
				n := len(v.data)
				if p >= 0 {
					n = p + 1
				}
				b.SetBytes(int64(n))
				b.ReportAllocs()
				for b.Loop() {
					got, _ := scan(v.data, 0, len(v.data), 3167, cdcMaskS)
					if got != p {
						b.Fatal(got, p)
					}
				}
			})
		}
	}
}

func ma431RefBoundary(d []byte) int {
	d = d[:min(len(d), cdcMaxChunkSize)]
	i := cdcMinChunkSize - cdcMaskLookback
	if i >= len(d) {
		return len(d)
	}
	var h uint64
	for ; i < cdcMinChunkSize-1 && i < len(d); i++ {
		h = (h << 1) + gearTable[d[i]]
	}
	p, h := cdcScan4(d, i, min(cdcTargetChunkSize-1, len(d)), h, cdcMaskS)
	if p >= 0 {
		return p + 1
	}
	if p, _ = cdcScan4(d, -p-1, len(d), h, cdcMaskL); p >= 0 {
		return p + 1
	}
	return len(d)
}
func BenchmarkMA431RealObjects(b *testing.B) {
	for _, fixture := range []string{"ENGINE_SOURCE", "GO_TOOL"} {
		path := os.Getenv("MA431_" + fixture)
		if path == "" {
			b.Fatal("set MA431_" + fixture)
		}
		data, e := os.ReadFile(path)
		if e != nil {
			b.Fatal(e)
		}
		x := 0
		for x < len(data) {
			a, z := ma431RefBoundary(data[x:]), findCDCBoundary(data[x:], true)
			if a != z {
				b.Fatal("different object boundary", fixture, x, a, z)
			}
			x += a
		}
		for _, l := range []struct {
			name string
			cut  func([]byte) int
		}{
			{"ref", ma431RefBoundary}, {"new", func(p []byte) int { return findCDCBoundary(p, true) }},
		} {
			b.Run(fixture+"/"+l.name, func(b *testing.B) {
				b.SetBytes(int64(len(data)))
				b.ReportAllocs()
				for b.Loop() {
					for i := 0; i < len(data); {
						i += l.cut(data[i:])
					}
				}
			})
		}
	}
}
