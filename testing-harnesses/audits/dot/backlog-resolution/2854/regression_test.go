package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func mergeBundleRun2854(a, b []bundleChunkDesc) ([]bundleChunkDesc, error) {
	out := make([]bundleChunkDesc, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		c := bytes.Compare(a[i].sha[:], b[j].sha[:])
		switch {
		case c < 0:
			out = append(out, a[i])
			i++
		case c > 0:
			out = append(out, b[j])
			j++
		default:
			if a[i].length != b[j].length {
				return nil, bundleErr("contradictory lengths")
			}
			out = append(out, a[i])
			i++
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out, nil
}
func planBundle2845(s *Store, id string, mode int) (bundleSnapshotPlan, error) {
	d, frame, e := s.readSnapshotFrame(id)
	if e != nil {
		return bundleSnapshotPlan{}, e
	}
	if mode == 0 {
		return s.planBundleSnapshotFrame(d, frame)
	}
	sp := bundleSnapshotPlan{d: d, frame: frame}
	if len(frame) > maxBundleDescriptor {
		return sp, bundleErr("descriptor too large")
	}
	sp.refs, e = bundleManifestRefs(d)
	if e != nil {
		return sp, e
	}
	var levels [][]bundleChunkDesc
	for refs := sp.refs; len(refs) > 0; {
		n := min(len(refs), 1024)
		parts := make([][]bundleChunkDesc, n)
		e = exportWorkers(n, func(i int, _ []byte) error {
			_, m, e := s.readBundleManifest(refs[i])
			if e == nil {
				parts[i], e = appendManifestChunks(nil, m)
			}
			return e
		})
		if e != nil {
			return sp, e
		}
		var size int
		for _, p := range parts {
			if int64(len(p)) > maxBundleChunkOccurrences-sp.occurrences-int64(size) {
				return sp, bundleErr("too many occurrences")
			}
			size += len(p)
		}
		sp.occurrences += int64(size)
		if mode == 1 {
			sp.plan = slices.Grow(sp.plan, size)
			for _, p := range parts {
				sp.plan = append(sp.plan, p...)
			}
		} else {
			run := make([]bundleChunkDesc, 0, size)
			for _, p := range parts {
				run = append(run, p...)
			}
			run, e = planBundleChunks(run)
			if e != nil {
				return sp, e
			}
			// Copy only compacted unique records before holding a run over later batches.
			if cap(run) > 2*len(run) {
				run = slices.Clone(run)
			}
			for level := 0; ; level++ {
				if level == len(levels) {
					levels = append(levels, run)
					break
				}
				if levels[level] == nil {
					levels[level] = run
					break
				}
				run, e = mergeBundleRun2854(levels[level], run)
				if e != nil {
					return sp, e
				}
				levels[level] = nil
			}
		}
		refs = refs[n:]
	}
	if mode == 1 {
		sp.plan, e = planBundleChunks(sp.plan)
	} else {
		for _, r := range levels {
			if r == nil {
				continue
			}
			if sp.plan == nil {
				sp.plan = r
			} else {
				sp.plan, e = mergeBundleRun2854(sp.plan, r)
				if e != nil {
					return sp, e
				}
			}
		}
	}
	if e != nil {
		return sp, e
	}
	for _, c := range sp.plan {
		sp.uniqueBytes += int64(c.length)
	}
	return sp, nil
}
func TestBacklogNativeBundleRuns2854(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var paths []string
	base := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	must(filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ".go" {
			i, e := d.Info()
			if e != nil {
				return e
			}
			if i.Size() >= 4096 && i.Size() <= 512<<10 {
				paths = append(paths, p)
			}
		}
		return nil
	}))
	if len(paths) < 2304 {
		t.Fatal("actual source corpus", len(paths))
	}
	for _, q := range []struct {
		name  string
		count int
	}{{"dense", 2304}, {"mixed", 2304}, {"diverse", 2304}} {
		t.Run(q.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			for i := 0; i < q.count; i++ {
				var body []byte
				if q.name == "dense" || q.name == "mixed" && i%2 == 0 {
					at := (i % 32) * 8192
					body = raw[at : at+256<<10]
				} else {
					body, e = os.ReadFile(paths[i])
					must(e)
				}
				_, e = s.PutObject("fixture", fmt.Sprintf("%04d", i), body, "", nil)
				must(e)
			}
			id := newUUIDv7()
			_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
			must(e)
			want, e := planBundle2845(s, id, 0)
			must(e)
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 3; j++ {
					mode := (rep + j) % 3
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					g, e := planBundle2845(s, id, mode)
					elapsed := time.Since(at)
					runtime.ReadMemStats(&m1)
					must(e)
					if !slices.Equal(g.plan, want.plan) || !slices.Equal(g.refs, want.refs) || !bytes.Equal(g.frame, want.frame) || g.occurrences != want.occurrences || g.uniqueBytes != want.uniqueBytes {
						t.Fatal("exact native plan differs")
					}
					t.Logf("actual %s mode=%d rep=%d refs=%d occurrences=%d unique=%d bytes=%d wall=%s allocated=%d plan cap=%d", q.name, mode, rep, len(g.refs), g.occurrences, len(g.plan), g.uniqueBytes, elapsed, m1.TotalAlloc-m0.TotalAlloc, cap(g.plan))
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
	// Test exact cross-run duplicate equality/conflicting lengths independently.
	var d [32]byte
	d[0] = 1
	a := []bundleChunkDesc{{d, 1}}
	b := []bundleChunkDesc{{d, 2}}
	if _, e := mergeBundleRun2854(a, b); e == nil {
		t.Fatal("mismatched length accepted")
	}
}
