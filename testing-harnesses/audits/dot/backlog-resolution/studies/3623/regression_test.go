package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeLR32Occupancy3623(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780/zs-erofs3448/source"
	files, e := filepath.Glob(filepath.Join(base, "many", "*"))
	must(e)
	sort.Strings(files)
	if len(files) < 1024 {
		t.Fatal("actual tiny corpus", len(files))
	}
	var tiny [][]byte
	for _, p := range files[:1024] {
		b, e := os.ReadFile(p)
		must(e)
		tiny = append(tiny, b)
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if len(src) < 64*(128<<10) {
		t.Fatal("actual source length")
	}
	ctx := context.Background()
	type metrics struct {
		Wall                                              time.Duration
		Alloc                                             uint64
		Current, Manifests, Unique, KeyCap, LenCap, Slots int
		TableBytes                                        int64
	}
	type profile struct {
		Name  string
		Data  [][]byte
		Trees bool
	}
	repeat := make([][]byte, 512)
	for i := range repeat {
		repeat[i] = src[:128<<10]
	}
	mixed := append([][]byte(nil), tiny[:256]...)
	for i := 0; i < 64; i++ {
		at := i * (128 << 10)
		mixed = append(mixed, src[at:at+(128<<10)])
	}
	for _, p := range []profile{{"actual-tiny", tiny, false}, {"actual-repeat", repeat, false}, {"actual-mixed", mixed, false}, {"actual-tree-pair", nil, true}} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		if !p.Trees {
			must(s.CreateBucket("reach-occupancy"))
			for i := 0; i < len(p.Data); i += 32 {
				var do []TransactionChange
				for j := i; j < min(len(p.Data), i+32); j++ {
					do = append(do, TransactionChange{Put: fmt.Sprintf("s3://reach-occupancy/k-%05d", j), Base64: p.Data[j]})
				}
				_, e := s.Transact(ctx, TransactionRequest{Version: 1, Do: do})
				must(e)
			}
		} else {
			for _, name := range []string{"source", "hybrid3495-holdout"} {
				w, e := s.fileTreeNew()
				must(e)
				_, e = w.SyncDir(filepath.Join("/workspace/scratch/59970b1bf780/zs-erofs3448", name), "/", FileTreeSyncOptions{Checksum: true})
				must(e)
				_, e = w.Commit()
				must(e)
				must(w.Close())
			}
		}
		must(s.Close())
		s, e = OpenStore(dir)
		must(e)
		var rows []metrics
		var exact *digestTable
		for i := 0; i < 3; i++ {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			beg := time.Now()
			r, e := s.reachabilityScan(false, nil)
			must(e)
			if !r.OK() || r.tbl == nil || r.mans == nil {
				t.Fatal("native live scan", r.Issues)
			}
			dur := time.Since(beg)
			runtime.ReadMemStats(&b)
			if exact == nil {
				exact = r.tbl
			} else {
				if exact.len() != r.tbl.len() {
					t.Fatal("repeat live cardinality")
				}
				for k, h := range exact.keys {
					j := r.tbl.find(h)
					if j < 0 || r.tbl.lens[j] != exact.lens[k] {
						t.Fatal("repeat exact live lengths")
					}
				}
			}
			z := metrics{Wall: dur, Alloc: b.TotalAlloc - a.TotalAlloc, Current: r.CurrentRootCount, Manifests: r.mans.len(), Unique: r.tbl.len(), KeyCap: cap(r.tbl.keys), LenCap: cap(r.tbl.lens), Slots: len(r.tbl.slots), TableBytes: int64(cap(r.tbl.keys))*32 + int64(cap(r.tbl.lens))*8 + int64(len(r.tbl.slots))*4}
			rows = append(rows, z)
		}
		var events, bytes int64
		unique := map[[32]byte]bool{}
		observed, e := s.reachabilityScanOpts(reachOpts{content: func(_, _ string, h [32]byte, n int64) { events++; bytes += n; unique[h] = true }})
		must(e)
		if !observed.OK() || observed.tbl.len() != exact.len() {
			t.Fatal("separate observed live union", observed.Issues)
		}
		for i, h := range exact.keys {
			j := observed.tbl.find(h)
			if j < 0 || observed.tbl.lens[j] != exact.lens[i] {
				t.Fatal("observed exact live lengths")
			}
		}
		t.Logf("actual %s native scan runs=%+v content-events=%d content-path-bytes=%d content-unique=%d volume/tree roots=%d/%d", p.Name, rows, events, bytes, len(unique), observed.VolumeRootCount, observed.FileTreeRootCount)
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(s.Close())
	}
}
