package main

import (
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

func TestMA419ExecutableMetaExact(t *testing.T) {
	r := rand.New(rand.NewPCG(419, 19))
	for n := range 70 {
		var all []exeUnit
		for range n*16 + 1 {
			u := exeUnit{va: r.Uint64() % 81, hash: r.Uint32() % 919}
			if u.va == 80 {
				u.va = math.MaxUint64
			}
			all = append(all, u)
		}
		if !slices.Equal(ma419exeUniqueUnits(slices.Clone(all)), exeUniqueUnits(slices.Clone(all))) {
			t.Fatal("alias or collision changed", n)
		}
	}
	path, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{path, os.Getenv("MA419_TOOL_BINARY")} {
		if p == "" {
			continue
		}
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		a, e := ma419exeParse(b)
		if e != nil {
			t.Fatal("original read", e)
		}
		z, e := exeParse(b)
		if e != nil {
			t.Fatal("candidate read", e)
		}
		if !slices.Equal(a.regions, z.regions) || !slices.Equal(a.units, z.units) {
			t.Fatal("edited the dictionary or regions")
		}
		t.Logf("MA419 verified bytes %d regions %d units %d", len(b), len(z.regions), len(z.units))
	}
}

var ma419Retained *exeImage

func BenchmarkMA419ExecutableMetadata(b *testing.B) {
	path := os.Getenv("MA419_TOOL_BINARY")
	if path == "" {
		var e error
		path, e = os.Executable()
		if e != nil {
			b.Fatal(e)
		}
	}
	bin, e := os.ReadFile(path)
	if e != nil {
		b.Fatal(e)
	}
	for _, p := range []struct {
		name  string
		parse func([]byte) (*exeImage, error)
	}{{"old", ma419exeParse}, {"compact", exeParse}} {
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x, e := p.parse(bin)
				if e != nil {
					b.Fatal(e)
				}
				ma419Retained = x
			}
		})
	}
	ma419Retained = nil
}
