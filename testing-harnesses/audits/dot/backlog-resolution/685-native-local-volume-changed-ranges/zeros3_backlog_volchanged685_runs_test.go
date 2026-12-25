package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func TestBacklogVolumeChangedRuns685(t *testing.T) {
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_678_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const stride = 16384
	const bs = 4096
	const count = 128
	initial, e := s.VolumeCreate(int64(count)*stride*bs, VolumeGeometry{Block: bs, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(initial.Volume, 0)
	if e != nil {
		t.Fatal(e)
	}
	put := func(i, j int) {
		off := (j * 2999) % (len(src) - bs)
		if _, e = w.WriteAt(src[off:off+bs], int64(i)*stride*bs); e != nil {
			t.Fatal(i, j, e)
		}
	}
	for i := 0; i < count; i++ {
		put(i, i)
	}
	a, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if a.tree.n == 0 {
		t.Fatal("expected native tree")
	}
	var roots []*VolumeRoot
	roots = append(roots, a)
	for batch, n := range []int{24, 3, 16, 5} {
		if batch == 3 {
			w.keep = true
		} // native compact-style fold to exercise different tree fallback
		for i := 0; i < n; i++ {
			k := (i*17 + batch*3) % count
			if batch%2 == 1 && i%3 == 1 {
				if e = w.Discard(int64(k)*stride*bs, bs); e != nil {
					t.Fatal(e)
				}
			} else {
				put(k, 1000+batch*100+i)
			}
		}
		r, e := w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		roots = append(roots, r)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	var readers []*VolumeReader
	for _, x := range roots {
		r, e := s.VolumeOpenReader(x.Volume, x.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Close()
		readers = append(readers, r)
	}
	common, folded := false, false
	type pair struct {
		a, b int
		want []diff678Span
	}
	var pairs []pair
	native := func(base, now *VolumeReader) (out []diff678Span, e error) {
		e = now.ChangedExtents(base, func(x VolumeChangedRange) error {
			if x.Off%bs != 0 || x.Len%bs != 0 {
				return fmt.Errorf("unaligned block range")
			}
			out = append(out, diff678Span{uint64(x.Off / bs), uint64((x.Off + x.Len) / bs)})
			return nil
		})
		return
	}
	for i, a := range readers {
		for j, b := range readers {
			if i == j {
				continue
			}
			if a.root.tree != b.root.tree {
				folded = true
			} else if len(a.root.runs) > 0 && len(b.root.runs) > 0 && a.root.runs[0] == b.root.runs[0] && len(a.root.runs) != len(b.root.runs) {
				common = true
			}
			want, _, e := diff678Stock(b, a)
			if e != nil {
				t.Fatal(e)
			}
			got, e := native(a, b)
			if e != nil || !reflect.DeepEqual(want, got) {
				t.Fatal("exact differing run pair", i, j, e, want, got)
			}
			pairs = append(pairs, pair{i, j, want})
		}
	}
	if !common || !folded {
		t.Fatal("native fixture must cover shared overlay prefix and changed-tree fallback", common, folded, roots)
	}
	// Immutable pinned views remain coherent during unrelated head publication.
	var wg sync.WaitGroup
	errch := make(chan error, 8)
	for j := 0; j < 8; j++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			for n := 0; n < 20; n++ {
				x := pairs[(j*7+n)%len(pairs)]
				got, e := native(readers[x.a], readers[x.b])
				if e != nil || !reflect.DeepEqual(got, x.want) {
					errch <- fmt.Errorf("pinned concurrent pair %d/%d: %v", x.a, x.b, e)
					return
				}
			}
		}(j)
	}
	nw, e := s.VolumeOpenWriter(a.Volume, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = nw.WriteAt(bytes.Repeat([]byte{44}, bs), 0); e != nil {
		t.Fatal(e)
	}
	if _, e = nw.Commit(); e != nil {
		t.Fatal(e)
	}
	nw.Close()
	wg.Wait()
	close(errch)
	for e := range errch {
		t.Fatal(e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	t.Logf("exact changed run layouts=%d pairs=%d shared_prefix=%t changed_tree=%t concurrent_scans=%d", len(roots), len(pairs), common, folded, 160)
}
