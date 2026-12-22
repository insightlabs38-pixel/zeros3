//go:build backloglab

package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNamespaceAdoptCheck(t *testing.T) {
	for _, n := range []int{1000, 16000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.ns.auto = false
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := range n {
				key := fmt.Sprintf("group/%03d/long-object-name-%09d", i/100, i)
				if _, e = backlogLabPut(s, "b", key, []byte("old"), "text/plain"); e != nil {
					t.Fatal(e)
				}
				if _, e = backlogLabPut(s, "b", key, []byte("current"), "text/plain"); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			g := s.ns.gen
			if g == nil {
				t.Fatal("no native generation")
			}
			obj, hist := g.tables()
			if obj.dir.Rows != n || hist.dir.Rows != n {
				t.Fatalf("rows %d/%d", obj.dir.Rows, hist.dir.Rows)
			}
			const reps = 5
			runtime.GC()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			for range reps {
				if e = g.check(); e != nil {
					t.Fatal(e)
				}
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&post)
			t.Logf("mode=adopt n=%d pages=%d elapsed=%s allocated=%d mallocs=%d", n, obj.pages()+hist.pages(), elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs)
			runtime.GC()
			runtime.ReadMemStats(&pre)
			start = time.Now()
			for range reps {
				var buf []byte
				for _, view := range []*nsTable{obj, hist} {
					for i := 0; i < view.pages(); i++ {
						buf, e = view.readPage(i, buf)
						if e != nil {
							t.Fatal(e)
						}
					}
				}
			}
			elapsed = time.Since(start)
			runtime.ReadMemStats(&post)
			t.Logf("mode=ordinary n=%d pages=%d elapsed=%s allocated=%d mallocs=%d", n, obj.pages()+hist.pages(), elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs)
			for i := 0; i < n; i += 17 {
				key := fmt.Sprintf("group/%03d/long-object-name-%09d", i/100, i)
				_, body, e := backlogLabGet(s, "b", key)
				if e != nil || !bytes.Equal(body, []byte("current")) {
					t.Fatalf("current row %s: %v", key, e)
				}
				vs, _, e := s.ListVersions("b", key)
				if e != nil || len(vs) != 1 || vs[0].size != 3 {
					t.Fatalf("history row %s: %v", key, e)
				}
			}
			if r, e := s.Verify(true); e != nil || !r.OK() {
				t.Fatalf("verify generation: %v", e)
			}
		})
	}
}
