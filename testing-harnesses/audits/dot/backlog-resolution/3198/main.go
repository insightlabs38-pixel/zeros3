package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"
)

type row struct {
	File           string
	Width, NonNull int
	WireSHA        string `json:"wire_sha"`
	DecodedSHA     string `json:"decoded_sha"`
}

var sink byte

type unit struct {
	page alpPage
	i    int
}

func load(root, manifest string) []unit {
	p, e := os.ReadFile(manifest)
	if e != nil {
		panic(e)
	}
	var rows []row
	if e = json.Unmarshal(p, &rows); e != nil {
		panic(e)
	}
	var out []unit
	for _, r := range rows {
		b, e := os.ReadFile(filepath.Join(root, r.File))
		if e != nil {
			panic(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.WireSHA {
			panic("source")
		}
		p, e := openALP(b, r.Width, r.NonNull, 1<<20)
		if e != nil {
			panic(e)
		}
		var raw []byte
		for i := range p.offs {
			a, e := p.vector(i, 1<<20)
			if e != nil {
				panic(e)
			}
			z, e := p.vectorFast(i, 1<<20)
			if e != nil || !bytes.Equal(z, a) {
				panic("full typed decode differential")
			}
			raw = append(raw, a...)
			out = append(out, unit{p, i})
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != r.DecodedSHA {
			panic("actual decoded SHA")
		}
	}
	return out
}
func run(units []unit, fast bool, n int) byte {
	var sum byte
	for k := 0; k < n; k++ {
		for _, u := range units {
			var a []byte
			var e error
			if fast {
				a, e = u.page.vectorFast(u.i, 1<<20)
			} else {
				a, e = u.page.vector(u.i, 1<<20)
			}
			if e != nil {
				panic(e)
			}
			if len(a) > 0 {
				sum ^= a[0] ^ a[len(a)-1]
			}
		}
	}
	sink = sum
	return sum
}
func main() {
	runtime.GOMAXPROCS(1)
	for j := 1; j < len(os.Args); j += 2 {
		units := load(os.Args[j], os.Args[j+1])
		values := 0
		for _, u := range units {
			values += min(u.page.vs, u.page.n-u.i*u.page.vs)
		}
		var times [2][]float64
		const repeat = 60
		for i := 0; i < 7; i++ {
			for k := 0; k < 2; k++ {
				a := (i + k) % 2
				t := time.Now()
				run(units, a == 1, repeat)
				times[a] = append(times[a], float64(time.Since(t).Nanoseconds())/float64(values*repeat))
			}
		}
		for _, x := range times {
			sort.Float64s(x)
		}
		fmt.Printf("actual set=%d vectors=%d values=%d full typed decode stock=%.3f fast=%.3f ns/value samples=%v\n", j/2, len(units), values, times[0][3], times[1][3], times)
	}
}
