package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
"slices"
"sync/atomic"
	"testing"
	"time"
)

var reachHintMode3710,reachPrior3710 atomic.Int64
// Test-only capacity policy; proof and every caller operation remain native.
func chooseReachHint3710(n int)int{
 switch reachHintMode3710.Load(){case 1:return min(n,64);case 2:return min(n,256);case 3:return max(0,n/4);case 4:return min(n,int(reachPrior3710.Load()+max(16,reachPrior3710.Load()/4)));default:return n}
}
func TestBacklogNativeLR32Occupancy3710(t *testing.T) {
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
        Policy int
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
	var wide [][]byte;seen:=map[string]bool{}
 must(filepath.WalkDir("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src",func(path string,d os.DirEntry,e error)error{if e!=nil{return e};if len(wide)>=4096{return nil};if d.IsDir()||filepath.Ext(path)!=".go"{return nil};b,e:=os.ReadFile(path);if e!=nil{return e};if len(b)==0{return nil};b=b[:min(2048,len(b))];if !seen[string(b)]{seen[string(b)]=true;wide=append(wide,b)};return nil}))
 if len(wide)!=4096{t.Fatal("actual wide source",len(wide))}
 highRepeat:=make([][]byte,4096);for i:=range highRepeat{highRepeat[i]=src[:32<<10]}
 for _, p := range []profile{{"actual-tiny", tiny, false}, {"actual-repeat", repeat, false}, {"actual-mixed", mixed, false}, {"actual-tree-pair", nil, true},{"actual-wide",wide,false},{"actual-wide-repeat",highRepeat,false}} {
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
		reachHintMode3710.Store(0)
        s, e = OpenStore(dir)
		must(e)
		var rows []metrics
		var exact *digestTable
		for _,policy := range []int{0,1,2,3,4,4,3,2,1,0} {
            reachHintMode3710.Store(int64(policy))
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
                reachPrior3710.Store(int64(exact.len()))
			} else {
				if exact.len() != r.tbl.len() || !slices.Equal(exact.keys,r.tbl.keys)||!slices.Equal(exact.lens,r.tbl.lens)||exact.clash!=r.tbl.clash {
					t.Fatal("repeat live cardinality")
				}
				for k, h := range exact.keys {
					j := r.tbl.find(h)
					if j < 0 || r.tbl.lens[j] != exact.lens[k] {
						t.Fatal("repeat exact live lengths")
					}
				}
			}
			z := metrics{Policy:policy,Wall: dur, Alloc: b.TotalAlloc - a.TotalAlloc, Current: r.CurrentRootCount, Manifests: r.mans.len(), Unique: r.tbl.len(), KeyCap: cap(r.tbl.keys), LenCap: cap(r.tbl.lens), Slots: len(r.tbl.slots), TableBytes: int64(cap(r.tbl.keys))*32 + int64(cap(r.tbl.lens))*8 + int64(len(r.tbl.slots))*4}
			rows = append(rows, z)
		}
		reachHintMode3710.Store(0)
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
