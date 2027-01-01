package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type page5374 struct {
	Cohort, First, Count, Vertices, Most int
	Root, SHA256                         string
	Raw                                  []byte
}

var sink5374 *annLinks

func TestNativeAdjacencySlab5374(t *testing.T) {
	file := filepath.Join(os.Getenv("ZS_ROOT5374"), "studies/5371/out/ordinal-pages.json.gz")
	f, e := os.Open(file)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	var pages []page5374
	if e = json.NewDecoder(z).Decode(&pages); e != nil || len(pages) < 64 {
		t.Fatal("actual page receipt", len(pages), e)
	}
	for _, p := range pages {
		if fmt.Sprintf("%x", sha256.Sum256(p.Raw)) != p.SHA256 || len(p.Root) != 64 {
			t.Fatal("page identity")
		}
		old, e := annLinksOf(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most)
		if e != nil || !bytes.Equal(old.encode(uint32(p.First)), p.Raw) {
			t.Fatal("native original", e)
		}
		for _, size := range []int{64, 128, 256, 512} {
			l, e := annLinksOf5374(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most, size)
			if e != nil || !bytes.Equal(l.encode(uint32(p.First)), p.Raw) {
				t.Fatal("variant parse", size, e)
			}
			for i, r := range l.links {
				if len(r) != cap(r) {
					t.Fatal("unfenced row", i, len(r), cap(r))
				}
				if len(r) > 0 {
					copy := slices.Clone(l.links)
					copy[i] = append(copy[i], uint32(0))
					if !bytes.Equal(l.encode(uint32(p.First)), p.Raw) {
						t.Fatal("COW append isolation")
					}
				}
			}
			for _, bad := range [][]byte{p.Raw[:len(p.Raw)-1], append(bytes.Clone(p.Raw), 0)} {
				a, e := annLinksOf(bad, uint32(p.First), p.Count, p.Vertices, p.Most)
				b, g := annLinksOf5374(bad, uint32(p.First), p.Count, p.Vertices, p.Most, size)
				if e == nil || g == nil || a != nil || b != nil || e.Error() != g.Error() {
					t.Fatal("refusal relative", e, g)
				}
			}
		}
	}
	for _, size := range []int{0, 64, 128, 256, 512} {
		run := func() {
			for _, p := range pages {
				var e error
				if size == 0 {
					sink5374, e = annLinksOf(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most)
				} else {
					sink5374, e = annLinksOf5374(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most, size)
				}
				if e != nil {
					panic(e)
				}
			}
		}
		allocs := testing.AllocsPerRun(5, run)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		for j := 0; j < 10; j++ {
			run()
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		t.Logf("actual pages%d slab%d allocs%.0f B%d elapsed%s", len(pages), size, allocs, (after.TotalAlloc-before.TotalAlloc)/10, elapsed/10)
	}
}
