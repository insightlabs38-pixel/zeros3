package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeSparseShrink2143(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	base := "/tmp/zs-resume/studies/2143"
	raw, e := os.ReadFile(base + "/fixture.json")
	must(e)
	// Use explicit tags to preserve names containing underscores.
	type arr struct {
		Shape, Nextshape []int64
		Regions          []struct{ Region, SHA256 string }
		OldSHA           string `json:"old_sha"`
		NewSHA           string `json:"new_sha"`
	}
	var fx struct {
		Files  map[string]string
		Arrays map[string]arr
	}
	must(json.Unmarshal(raw, &fx))
	for k, want := range fx.Files {
		b, e := os.ReadFile(filepath.Join(base, "actual", k))
		must(e)
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != want {
			t.Fatal("actual external fixture", k)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	hash := func(tree string, gen uint64, k, region string) string {
		b, _, e := s.ArrayRead(tree, gen, k, region, false)
		must(e)
		h := sha256.Sum256(b)
		return hex.EncodeToString(h[:])
	}
	physical := func(tree string, gen uint64, name string) map[string]string {
		rd, e := s.FileTreeOpenReader(tree, gen)
		must(e)
		defer rd.Close()
		m := map[string]string{}
		must(rd.Walk(name, func(i FileTreeInfo) error {
			if i.Type == 0 && i.Path != "" {
				f, e := rd.Open(path.Join(name, i.Path))
				if e != nil {
					return e
				}
				b := make([]byte, f.Info.Size)
				if _, e = f.ReadAt(b, 0); e != nil {
					return e
				}
				h := sha256.Sum256(b)
				m[i.Path] = hex.EncodeToString(h[:])
			}
			return nil
		}))
		return m
	}
	for _, name := range []string{"small-plain", "small-sharded", "huge"} {
		a := fx.Arrays[name]
		t.Run(name, func(t *testing.T) {
			var original map[string]string
			var stats [5]int
			pairs := 3
			if name == "huge" {
				pairs = 1
			}
			for j := range pairs {
				for z := 0; z < 2; z++ {
					candidate := (j+z)%2 != 0
					if name == "huge" && !candidate {
						continue
					}
					first, e := s.ArrayImportDir(ctx, base+"/actual", "", "")
					must(e)
					if name != "huge" && hash(first.Tree, first.Generation, name, "") != a.OldSHA {
						t.Fatal("old exact")
					}
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					req := ArrayChange{Tree: first.Tree, Expect: first.Generation, Path: name, Layout: &ArrayLayout{Shape: a.Nextshape}}
					var res ArrayCommit
					if candidate {
						res, e = s.ArrayChange(ctx, req)
					} else {
						res, e = s.stockArrayChange2143(ctx, req)
					}
					must(e)
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					if res.Generation != first.Generation+1 {
						t.Fatal("one generation", res)
					}
					if name != "huge" && hash(first.Tree, res.Generation, name, "") != a.NewSHA {
						t.Fatal("exact full shrunk array")
					}
					for _, q := range a.Regions {
						if hash(first.Tree, res.Generation, name, q.Region) != q.SHA256 {
							t.Fatal("exact physical range", q)
						}
					}
					chk, e := s.ArrayCheck(first.Tree, res.Generation, name, false)
					must(e)
					if chk.Damaged != 0 {
						t.Fatal(chk)
					}
					now := physical(first.Tree, res.Generation, name)
					counts := [5]int{res.Files, res.Encoded, res.Kept, res.Removed, res.Emptied}
					if j == 0 && z == 0 {
						original, stats = now, counts
					} else if name != "huge" && (!reflect.DeepEqual(original, now) || counts != stats) {
						t.Fatal("exact stock physical output and counters", original, now, stats, counts)
					}
					if name != "huge" && hash(first.Tree, first.Generation, name, "") != a.OldSHA {
						t.Fatal("old generation changed")
					}
					t.Logf("actual %s pair=%d candidate=%t wall=%d alloc=%d files=%d counters=%v", name, j, candidate, wall.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, len(now), counts)
					if candidate && j == 0 {
						rd, e := s.FileTreeOpenReader(first.Tree, res.Generation)
						must(e)
						out, e := os.MkdirTemp(base, "native-"+name+"-")
						must(e)
						must(os.Remove(out))
						_, e = rd.Export(name, out, false)
						must(e)
						rd.Close()
						t.Logf("actual external export %s %s", name, out)
						if name != "huge" {
							req.Expect = res.Generation
							req.Layout = &ArrayLayout{Shape: a.Shape}
							g, e := s.ArrayChange(ctx, req)
							must(e)
							for _, q := range a.Regions {
								if hash(first.Tree, g.Generation, name, q.Region) != q.SHA256 {
									t.Fatal("grow fallback retained values")
								}
							}
						}
					}
				}
			}
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
