package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type span2715 struct {
	pack   int32
	lo, hi uint64
}

func spanPages2715(in []span2715, sz uint64) (pages int, runs int) {
	q := append([]span2715(nil), in...)
	for i := range q {
		q[i].lo /= sz
		q[i].hi = (q[i].hi + sz - 1) / sz
	}
	sort.Slice(q, func(i, j int) bool {
		if q[i].pack != q[j].pack {
			return q[i].pack < q[j].pack
		}
		return q[i].lo < q[j].lo
	})
	var prev span2715
	for i, x := range q {
		if i == 0 || x.pack != prev.pack || x.lo > prev.hi {
			runs++
			pages += int(x.hi - x.lo)
			prev = x
			continue
		}
		if x.hi > prev.hi {
			pages += int(x.hi - prev.hi)
			prev.hi = x.hi
		}
	}
	return
}
func TestBacklogManifestLocality2715(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var keys []string
	var bodies [][]byte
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
		if len(v) == 0 || len(v) > 64<<10 {
			return nil
		}
		k, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		bodies = append(bodies, v)
		return nil
	}))
	if len(keys) != 1200 {
		t.Fatal("genuine source rows", len(keys))
	}
	for _, reverse := range []bool{false, true} {
		root := t.TempDir()
		s, e := OpenStore(root)
		must(e)
		must(s.CreateBucket("fixture"))
		for i := range keys {
			j := i
			if reverse {
				j = len(keys) - 1 - i
			}
			_, e = s.PutObject("fixture", keys[j], bodies[j], "", nil)
			must(e)
		}
		s.sealSegments()
		must(s.Close())
		measure := func(label string) {
			s, e := OpenStore(root)
			must(e)
			defer s.Close()
			st := s.packSnap()
			for _, start := range []int{0, 500} {
				var spans []span2715
				var useful uint64
				loose := 0
				for i := start; i < start+500; i++ {
					o, e := s.lookupObject("fixture", keys[i])
					must(e)
					_, e = s.manifestCreatedAt(o, nil)
					must(e)
					_, got, e := s.GetObject("fixture", keys[i])
					must(e)
					if !bytes.Equal(got, bodies[i]) {
						t.Fatal("exact source body", i)
					}
					loc, ok := st.lookup(o.manifestSHA256)
					if !ok {
						loose++
						continue
					}
					ent := st.locEntry(o.manifestSHA256, loc)
					n := uint64(ent.stored) + uint64(ent.recHdr())
					spans = append(spans, span2715{loc.pack, loc.off, loc.off + n})
					useful += n
				}
				if len(spans) == 0 {
					t.Fatal("no native packed manifests")
				}
				for _, sz := range []uint64{16 << 10, 64 << 10} {
					p, r := spanPages2715(spans, sz)
					t.Logf("actual reverse=%v %s start=%d page=%d packed=%d loose=%d exact record bytes=%d union pages=%d page runs=%d contiguous lower bound pages=%d", reverse, label, start, sz, len(spans), loose, useful, p, r, (useful+sz-1)/sz)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		}
		measure("sealed")
		_, e = gcCollect(root, true)
		must(e)
		r, e := repackStore(root, repackOptions{Tier: "all", TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
		must(e)
		if !r.LiveSetOK {
			t.Fatal(fmt.Sprint(r.Issues))
		}
		measure("repacked")
	}
}
