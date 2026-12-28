package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type tileZlibCostSource2984 struct {
	*storeRepSource
	logical int64
	calls   int
}

func (s *tileZlibCostSource2984) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	n, e := s.storeRepSource.ReadAt(id, p, off)
	s.logical += int64(n)
	s.calls++
	return n, e
}
func tileZlibCPU2984() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogTileZlibReplayCost2984(t *testing.T) {
	t.Setenv("ZEROS3_EXPERIMENTAL_TILE_ZLIB", "1")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct{ Path, File string }
	var a struct{ Tiles []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2930/out/result.json")
	must(e)
	must(json.Unmarshal(b, &a))
	var scale []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2939/out/result.json")
	must(e)
	must(json.Unmarshal(b, &scale))
	var paths []string
	for _, v := range a.Tiles {
		paths = append(paths, filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", v.Path))
	}
	for _, v := range scale {
		paths = append(paths, filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metascale2939/__meta", v.File))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("family"))
	for i, name := range paths {
		body, e := os.ReadFile(name)
		must(e)
		v, e := s.PutObject("family", fmt.Sprint(i), body, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
		must(e)
		if e = s.repBuild(m); errors.Is(e, errRepUnsupported) {
			continue
		} else {
			must(e)
		}
		root, e := s.loadRepRoot(m.ManifestUUID)
		must(e)
		src := s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		top, e := env.loadRep(root.Rep)
		must(e)
		type item struct {
			pos int64
			m   repMember
		}
		var items []item
		var pos int64
		for _, x := range top.Members {
			if x.Role == repDerived {
				items = append(items, item{pos, x})
			}
			pos += x.Size
		}
		for j, x := range items {
			if j != 0 && j != len(items)/2 && j != len(items)-1 {
				continue
			}
			ch, e := env.loadRep(x.m.Child)
			must(e)
			if ch.Kind != repKindTileZlib {
				t.Fatal("wrapper")
			}
			gz, e := env.loadRep(ch.Members[0].Child)
			must(e)
			g, e := gzipRecipe(gz)
			must(e)
			plain := gz.Members[g.nTable].Size
			cl, e := repClosureFromSource(&repRoot{Rep: x.m.Child, Descs: root.Descs}, src)
			must(e)
			var logical int64
			for _, c := range cl.chunks {
				logical += c.Length
			}
			for _, off := range []int64{0, x.m.Size / 2} {
				n := min(int64(4096), x.m.Size-off)
				for rep := 0; rep < 3; rep++ {
					runtime.GC()
					cpu := tileZlibCPU2984()
					wall := time.Now()
					var fetched int64
					var calls int
					for k := 0; k < 8; k++ {
						base := s.newRepSource(root.Descs, nil)
						q := &tileZlibCostSource2984{storeRepSource: base}
						ee := &repEnv{Src: q, Limits: repProdLimits}
						c, e := ee.open(x.m.Child)
						must(e)
						fn, e := repRangeReader(c, off, n)
						must(e)
						if fn == nil {
							t.Fatal("selected native wrapper")
						}
						var out bytes.Buffer
						must(fn(&out))
						if !bytes.Equal(out.Bytes(), body[x.pos+off:x.pos+off+n]) {
							t.Fatal("wire")
						}
						fetched += q.logical
						calls += q.calls
						base.close()
					}
					t.Logf("actual %s child=%d compressed=%d plain=%d offset=%d selected=%d closure=%d samples=8 cpu_ns=%d wall=%s actual logical=%d calls=%d", filepath.Base(name), j, x.m.Size, plain, off, n, logical, tileZlibCPU2984()-cpu, time.Since(wall), fetched, calls)
				}
			}
		}
		src.close()
	}
}
