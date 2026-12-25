package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type graph270Root struct {
	sha  [32]byte
	id   string
	sign int64
	t    tier
}

func graph270New(tracked bool) *graphDelta {
	d := &graphDelta{mans: map[[32]byte]*graphManDelta{}, ids: map[string]int64{}, shas: map[string][32]byte{}}
	if tracked {
		d.idT = map[string]tierDelta{}
	}
	return d
}
func graph270Stock(events []graph270Root, tracked bool) *graphDelta {
	d := graph270New(tracked)
	for _, r := range events {
		d.root(r.sha, r.id, r.sign, r.t)
	}
	return d
}
func graph270Arena(events []graph270Root, tracked bool) *graphDelta {
	d := graph270New(tracked)
	var slab []graphManDelta
	for _, r := range events {
		e := d.mans[r.sha]
		if e == nil {
			if len(d.mans) < 8 {
				e = &graphManDelta{id: r.id}
			} else {
				if len(slab) == 0 {
					slab = make([]graphManDelta, 32)
				}
				e = &slab[0]
				slab = slab[1:]
				e.id = r.id
			}
			d.mans[r.sha] = e
		}
		e.net += r.sign
		e.dt[r.t] += r.sign
		if d.idT != nil {
			x := d.idT[r.id]
			x[r.t] += r.sign
			d.idT[r.id] = x
		}
		d.ids[r.id] += r.sign
		if r.sign > 0 {
			d.shas[r.id] = r.sha
		}
		d.roots += r.sign
		d.n++
	}
	return d
}
func TestBacklogGraph270RootCells(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	// Exact actual maintained roots from a public CLDR source collection.
	paths := []string{}
	e := filepath.WalkDir(filepath.Join(root, "ref64-structured/cldr-dates"), func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(p) == ".json" {
			info, e := d.Info()
			if e != nil {
				return e
			}
			if info.Size() > 0 && info.Size() <= 128<<10 {
				paths = append(paths, p)
			}
		}
		return nil
	})
	if e != nil || len(paths) < 256 {
		t.Fatal("actual source fixture", len(paths), e)
	}
	if len(paths) > 1024 {
		paths = paths[:1024]
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var roots []graph270Root
	for i, p := range paths {
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		ent, e := seal199Put(s, "b", fmt.Sprint(i), raw, "application/octet-stream", nil)
		if e != nil {
			t.Fatal(e)
		}
		roots = append(roots, graph270Root{ent.manifestSHA256, ent.manifestUUID, 1, tierHot})
	}
	for _, n := range []int{4, 32, 256, len(roots)} {
		var events []graph270Root
		for i := range n {
			a := roots[i]
			events = append(events, a)
			if i%3 == 0 {
				a.sign = -1
				events = append(events, a)
				a.sign = 1
				a.t = tierCold
				events = append(events, a)
			}
			if i%7 == 0 {
				a.sign = 1
				events = append(events, a)
			}
		}
		for _, tracked := range []bool{false, true} {
			old, new := graph270Stock(events, tracked), graph270Arena(events, tracked)
			if !reflect.DeepEqual(old, new) {
				t.Fatal("exact native root delta fields")
			}
			for rep := 0; rep < 4; rep++ {
				for _, slab := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 64; i++ {
						var x *graphDelta
						if slab {
							x = graph270Arena(events, tracked)
						} else {
							x = graph270Stock(events, tracked)
						}
						runtime.KeepAlive(x)
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("actual_roots=%d events=%d tracked=%t rep=%d slab=%t time=%s alloc=%d objects=%d", n, len(events), tracked, rep, slab, d, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
