//go:build backloglab && linux

package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func backlogSmallBody(i, size int, text bool) []byte {
	if text {
		return backlogBudgetText(uint64(700+i), size)
	}
	r := rand.New(rand.NewPCG(uint64(1234+i), 89))
	v := make([]byte, size)
	for j := range v {
		v[j] = byte(r.Uint32())
	}
	return v
}
func TestBacklogSmallPackEconomics(t *testing.T) {
	oldSmall, oldDirect := smallObjectSegments, directPackMinBytes
	defer func() { smallObjectSegments, directPackMinBytes = oldSmall, oldDirect }()
	smallObjectSegments, directPackMinBytes = false, 0
	for _, shape := range []struct {
		name      string
		n, size   int
		textEvery int
	}{{"tiny-random", 1000, 1024, 0}, {"dense-random", 24, 4096, 0}, {"dense-text", 1000, 4096, 1}, {"mixed", 3, 32768, 4}} {
		if shape.name != "mixed" && shape.name != "dense-random" {
			continue
		}
		for _, flag := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", shape.name, flag), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				text := func(i int) bool { return shape.textEvery > 0 && i%shape.textEvery == 0 }
				for i := range shape.n {
					if _, e = backlogLabPut(s, "b", fmt.Sprintf("k/%08d", i), backlogSmallBody(i, shape.size, text(i)), "application/octet-stream"); e != nil {
						t.Fatal(e)
					}
				}
				g := &rgGraph{s: s, pol: OptimizePolicy{JointPlacement: true, PackSmall: flag}.norm(), block: 4096, cid: map[[32]byte]int32{}}
				var comps []int32
				e = filepath.WalkDir(filepath.Join(root, "chunks"), func(path string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() {
						return nil
					}
					h, e := decodeHexSHA256(d.Name())
					if e != nil {
						return e
					}
					b, e := s.casRead(h)
					if e != nil {
						return e
					}
					comps = append(comps, g.comp(h, int64(len(b)), packPriceLen(b)+packRecordBytes))
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				g.nodes = []*rgNode{{live: true, size: int64(shape.n * shape.size), opts: []*rgOpt{{kind: rgCDC, comps: comps}}}}
				g.partition()
				model := newRGEval(g, []int32{0})
				p, w := model.projectedPackBytes()
				t.Logf("native-model shape=%s flag=%v physical=%d rewrite=%d", shape.name, flag, p, w)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				before, _, e := backlogBudgetDisk(root)
				bDirs, bFiles, bCount := backlogChunkAlloc(root)
				if e != nil {
					t.Fatal(e)
				}
				opt := defaultCompactOptions()
				opt.TargetBytes = 1 << 20
				opt.MinBytes = opt.TargetBytes / packMinFraction
				opt.PackSmall = flag
				opt.MigrationWeight = 0.1
				start := time.Now()
				r, e := compactStore(root, opt)
				elapsed := time.Since(start)
				if e != nil {
					t.Fatal(e)
				}
				after, _, e := backlogBudgetDisk(root)
				aDirs, aFiles, aCount := backlogChunkAlloc(root)
				t.Logf("chunk-allocation before dirs=%d files=%d dirs-count=%d after dirs=%d files=%d dirs-count=%d", bDirs, bFiles, bCount, aDirs, aFiles, aCount)
				if e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				for i := range shape.n {
					_, body, e := backlogLabGet(s, "b", fmt.Sprintf("k/%08d", i))
					if e != nil || !bytes.Equal(body, backlogSmallBody(i, shape.size, text(i))) {
						t.Fatalf("read %d: %v", i, e)
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatalf("verify %v", e)
				}
				t.Logf("shape=%s pack-small=%v allocated-before=%d after=%d loose=%d deferred=%d packed=%d packed-bytes=%d removed=%d elapsed=%v", shape.name, flag, before, after, r.LooseChunks, r.DeferredChunks, r.ChunksPacked, r.PackBytes, r.LooseBytesRemoved, elapsed)
			})
		}
	}
}

func backlogChunkAlloc(root string) (dirs, files, count int64) {
	e := filepath.WalkDir(filepath.Join(root, "chunks"), func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		st := info.Sys().(*syscall.Stat_t)
		if d.IsDir() {
			dirs += st.Blocks * 512
			count++
		} else {
			files += st.Blocks * 512
		}
		return nil
	})
	if e != nil {
		panic(e)
	}
	return
}
