package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeListTimestampParallel2689(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	var keys []string
	var bodies [][]byte
	var staged []TransactionChange
	flush := func() {
		if len(staged) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
			must(e)
			staged = nil
		}
	}
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 1200 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 256<<10 {
			return nil
		}
		k, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		bodies = append(bodies, v)
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		if len(staged) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	if len(keys) < 1100 {
		t.Fatal("actual corpus", len(keys))
	}
	type ts struct {
		at time.Time
		e  error
	}
	timed := func(maxKeys, workers int, pre bool) ([]ts, []byte, int) {
		page, e := s.listObjects("fixture", "", "", "", maxKeys, true)
		must(e)
		if len(page.contents) != maxKeys {
			t.Fatal("actual page", len(page.contents))
		}
		results := make([]ts, len(page.contents))
		get := func(h *packHandles, i int) (time.Time, error) {
			at, e := s.manifestCreatedAt(page.contents[i].entry, h)
			if cap(h.buf)+cap(h.out) > 256<<10 {
				h.buf, h.out = nil, nil
			}
			return at, e
		}
		w := httptest.NewRecorder()
		if !pre {
			h := &packHandles{fds: &s.fds, scratch: true}
			defer h.close()
			writeListPage(w, "fixture", "", "", "", "", maxKeys, &page, listFirst{}, func(i int) (time.Time, error) {
				at, e := get(h, i)
				results[i] = ts{at, e}
				return at, e
			})
		} else {
			parallelForState(len(page.contents), workers, 8, func() *packHandles { return &packHandles{fds: &s.fds, scratch: true} }, (*packHandles).close, func(h *packHandles, i int) { at, e := get(h, i); results[i] = ts{at, e} })
			writeListPage(w, "fixture", "", "", "", "", maxKeys, &page, listFirst{}, func(i int) (time.Time, error) { return results[i].at, results[i].e })
		}
		return results, bytes.Clone(w.Body.Bytes()), w.Code
	}
	for _, n := range []int{32, 256, 1000} {
		s.purgeReadCaches()
		want, xml, code := timed(n, 1, false)
		if code != 200 {
			t.Fatal("actual native XML", code)
		}
		for _, w := range []int{1, 2, 4, 8} {
			for rep := 0; rep < 5; rep++ {
				for a0 := 0; a0 < 2; a0++ {
					a := (a0 + rep) % 2
					s.purgeReadCaches()
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					got, body, status := timed(n, w, a == 1)
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					if status != code || !bytes.Equal(xml, body) || !slices.EqualFunc(want, got, func(x, y ts) bool { return x.at.Equal(y.at) && x.e == nil && y.e == nil }) {
						t.Fatal("exact native LIST", n, w, a)
					}
					t.Logf("actual rows=%d workers=%d arm=%d rep=%d xml=%d wall=%s alloc=%d", n, w, a, rep, len(body), wall, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		}
	}
	for i, k := range keys {
		_, v, e := s.GetObject("fixture", k)
		must(e)
		if !bytes.Equal(v, bodies[i]) {
			t.Fatal("actual current", fmt.Sprint(i))
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
