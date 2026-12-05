package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMA58AliasPrepare(t *testing.T) {
	dest := os.Getenv("MA58_ALIAS_SAVE")
	if dest == "" {
		t.Skip("explicit alias fixture directory required")
	}
	l := newAuthLab(t)
	a := b5Text(58881, 4096)
	b := b5Text(58882, 4099)
	c := b5Text(58883, 4113)
	for i := 0; i < 8192; i++ {
		prefix := "out"
		if i%8 == 0 {
			prefix = "in"
		}
		key := fmt.Sprintf("%s/alias-%05d", prefix, i)
		prior := a
		if i%17 == 4 {
			prior = b
		}
		// Repeat identical content across distinct keys while preserving one
		// purposefully separate outside digest for reference accounting.
		if prefix == "out" && i%3 == 0 {
			prior = c
		}
		l.put(key, prior)
		if i%7 == 0 {
			l.put(key, b)
		}
	}
	l.close()
	mustOK(t, os.MkdirAll(dest, 0700))
	mustOK(t, os.CopyFS(dest, os.DirFS(l.dir)))
	t.Log("MA58ALIASES keys=8192 versioned_fraction=1/7 three shared exact bodies")
}

func BenchmarkMA58Aliases(b *testing.B) {
	dir := os.Getenv("MA58_ALIAS_STORE")
	if dir == "" {
		b.Skip("optional native alias fixture")
	}
	s, e := OpenStore(dir)
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	for _, mode := range []string{"all", "in"} {
		b.Run(mode, func(b *testing.B) {
			p := df24Policy(OptimizePolicy{})
			p.Order = "newest"
			if mode == "in" {
				p.Bucket, p.Prefix = "b", "in/"
			}
			b.ReportAllocs()
			for b.Loop() {
				g, e := s.rgBuild(b.Context(), p.norm())
				if e != nil {
					b.Fatal(e)
				}
				if len(g.nodes) < 2 {
					b.Fatal("aliased histories lost distinct contents")
				}
				ma58GraphSink = g
				g.close()
			}
		})
	}
}
