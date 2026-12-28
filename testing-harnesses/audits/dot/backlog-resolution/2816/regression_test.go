package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogViewCatalogPhysical2816(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2806/fixtures/catalog.json")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("source catalog")
	}
	var d struct {
		Refs map[string]json.RawMessage `json:"refs"`
	}
	must(json.Unmarshal(raw, &d))
	sparse := map[string]json.RawMessage{}
	r := rand.New(rand.NewPCG(2816, 3))
	keys := make([]string, 0, len(d.Refs))
	for k := range d.Refs {
		keys = append(keys, k)
	}
	// Deterministic sparse subset across map iteration.
	slices.Sort(keys)
	for _, k := range keys {
		if k[0] == '.' || r.IntN(8) == 0 {
			sparse[k] = d.Refs[k]
		}
	}
	sparseRaw, e := json.Marshal(map[string]any{"version": 1, "refs": sparse})
	must(e)
	compact, e := os.ReadFile("/tmp/zs-resume/studies/2808/fixtures/catalog-256.zvr")
	must(e)
	for _, set := range []struct {
		name string
		raw  []byte
	}{{"full", raw}, {"sparse", sparseRaw}} {
		want, e := datasetCatalog(set.raw)
		must(e)
		var buf bytes.Buffer
		start := time.Now()
		w, e := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
		must(e)
		_, e = w.Write(set.raw)
		must(e)
		must(w.Close())
		t.Logf("%s original=%d gzip-fast=%d encode=%s", set.name, len(set.raw), buf.Len(), time.Since(start))
		arms := []struct {
			name string
			b    []byte
		}{{"raw", set.raw}, {"gzip-fast", buf.Bytes()}}
		if set.name == "full" {
			arms = append(arms, struct {
				name string
				b    []byte
			}{"compact-dense", compact})
		}
		for _, arm := range arms {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			disk := func() int64 {
				var n int64
				must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if !d.IsDir() {
						n += allocatedBytes(p)
					}
					return nil
				}))
				return n
			}
			before, e := s.computeStats(statsScope{})
			must(e)
			beforeDisk := disk()
			id := newUUIDv7()
			res, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
				return fn(1, &FileTreeOp{Op: "put", Path: "/catalog", Data: arm.b})
			})
			must(e)
			after, e := s.computeStats(statsScope{})
			must(e)
			allocated := disk() - beforeDisk
			must(s.Close())
			s, e = OpenStore(root)
			must(e)
			v, e := s.FileTreeOpenReader(id, res.Root.Gen)
			must(e)
			f, e := v.Open("/catalog")
			must(e)
			for i := 0; i < 3; i++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				body, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				read := time.Since(at)
				if !bytes.Equal(body, arm.b) {
					t.Fatal("native stored bytes")
				}
				if arm.name == "gzip-fast" {
					z, e := gzip.NewReader(bytes.NewReader(body))
					must(e)
					body, e = io.ReadAll(z)
					must(e)
					must(z.Close())
				}
				if arm.name != "compact-dense" {
					if !bytes.Equal(body, set.raw) {
						t.Fatal("original catalog digest")
					}
					got, e := datasetCatalog(body)
					must(e)
					if !reflect.DeepEqual(got, want) {
						t.Fatal("native catalog semantic equality")
					}
				}
				runtime.ReadMemStats(&b)
				t.Logf("%s %s repeat=%d native unique delta=%d allocated=%d read=%s total=%s alloc=%d", set.name, arm.name, i, after.UniqueReachableChunkBytes-before.UniqueReachableChunkBytes, allocated, read, time.Since(at), b.TotalAlloc-a.TotalAlloc)
			}
			must(v.Close())
			must(s.Close())
		}
	}
}
