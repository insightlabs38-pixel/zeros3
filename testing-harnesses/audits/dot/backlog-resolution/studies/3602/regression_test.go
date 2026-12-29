package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type countNativeNAR3602 struct {
	r    io.ReaderAt
	n, c int64
}

func (r *countNativeNAR3602) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.n += int64(n)
	r.c++
	return n, e
}
func TestBacklogNativeNARMetaWindows3602(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var in struct {
		Rows []struct {
			Name, Source string
			Wire         int64
			WireSHA      string `json:"wire_sha"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3543/out/result.json")
	must(e)
	must(json.Unmarshal(b, &in))
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	roots := map[string]*VolumeRoot{}
	base := "/workspace/scratch/59970b1bf780/zs-nar3543/"
	for _, tag := range []string{"original", "holdout", "listing3588-fixtures/valid"} {
		r, e := s.VolumeImportFile(base+tag+".nar", g)
		must(e)
		roots[tag] = r
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.Close())
	type metrics struct {
		Reads, Calls int64
		Alloc        uint64
		Wall         time.Duration
	}
	for _, tag := range []string{"original", "holdout", "listing3588-fixtures/valid"} {
		var exactNodes []narIndexNode
		var exactChildren []int
		r0 := roots[tag]
		all := map[int][]metrics{}
		for round := 0; round < 2; round++ {
			order := []int{0, 128, 1024, 4096, 16384, -4096, -1024}
			if round == 1 {
				order = []int{-1024, -4096, 16384, 4096, 1024, 128, 0}
			}
			for _, size := range order {
				s, e := OpenStore(dir)
				must(e)
				r, e := s.VolumeOpenReader(r0.Volume, r0.Gen)
				must(e)
				rr := &countNativeNAR3602{r: r}
				var input io.ReaderAt = rr
				if size > 0 {
					input = &narMetaWindow3600{r: rr, base: 0, end: r.Size(), buf: make([]byte, size)}
				} else if size == -4096 {
					input = newNarMetaWindowLRU3610(rr, 0, r.Size(), 4096, 2)
				} else if size == -1024 {
					input = newNarMetaWindowLRU3610(rr, 0, r.Size(), 1024, 4)
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				v, e := OpenNAR(input, r.Size(), 0, 0)
				d := time.Since(start)
				runtime.ReadMemStats(&b)
				must(e)
				if exactNodes == nil {
					exactNodes = append([]narIndexNode(nil), v.nodes...)
					exactChildren = append([]int(nil), v.children...)
				} else if !reflect.DeepEqual(exactNodes, v.nodes) || !reflect.DeepEqual(exactChildren, v.children) {
					t.Fatal("exact native index", tag, size)
				}
				all[size] = append(all[size], metrics{rr.n, rr.c, b.TotalAlloc - a.TotalAlloc, d})
				// After index creation, restore original ReaderAt for selected payload.
				v.r = r
				f, e := os.Open(base + tag + ".nar")
				must(e)
				for _, node := range v.nodes {
					if node.kind != 1 || node.data.n == 0 {
						continue
					}
					n := min(node.data.n, int64(4096))
					x, y := make([]byte, n), make([]byte, n)
					_, e = f.ReadAt(x, node.data.off)
					must(e)
					_, e = r.ReadAt(y, node.data.off)
					must(e)
					if sha256.Sum256(x) != sha256.Sum256(y) {
						t.Fatal("native selected payload")
					}
					break
				}
				must(f.Close())
				must(r.Close())
				must(s.Close())
			}
		}
		t.Logf("actual native %s nodes=%d baseline=%+v 128=%+v 1KiB=%+v 4KiB=%+v 16KiB=%+v 4KiB-two=%+v 1KiB-four=%+v", tag, len(exactNodes), all[0], all[128], all[1024], all[4096], all[16384], all[-4096], all[-1024])
	}
}
