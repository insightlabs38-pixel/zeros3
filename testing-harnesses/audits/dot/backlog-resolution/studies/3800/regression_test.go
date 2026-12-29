package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
 "sync/atomic"
	"testing"
	"time"
)

var volStoredReads3800,volStoredBytes3800 atomic.Uint64
func TestBacklogNativeDirtyReadAttribution3800(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3761/out/checkpoint-ops.json")
	must(e)
	var ops []struct {
		Source, Target string
		SourceSHA      string `json:"source_sha"`
		TargetSHA      string `json:"target_sha"`
		Pages          []int
	}
	must(json.Unmarshal(raw, &ops))
	if len(ops) != 2 {
		t.Fatal("actual checkpoints")
	}
	base := "/workspace/scratch/59970b1bf780/zs-wal3747"
	for _, op := range ops {
		for _, block := range []int{4096, 16384, 65536} {
			t.Run(fmt.Sprintf("%s-%d", op.Target, block), func(t *testing.T) {
				a, e := os.ReadFile(filepath.Join(base, op.Source, "db.sqlite"))
				must(e)
				b, e := os.ReadFile(filepath.Join(base, op.Target, "db.sqlite"))
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(a)) != op.SourceSHA || fmt.Sprintf("%x", sha256.Sum256(b)) != op.TargetSHA {
					t.Fatal("actual inputs")
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				w, e := s.volumeCreateWriter(int64(len(a)), VolumeGeometry{Block: block})
				must(e)
				n, e := w.WriteAt(a, 0)
				must(e)
				if n != len(a) {
					t.Fatal("source")
				}
				root, e := w.Commit()
				must(e)
				must(w.Close())
				w, e = s.VolumeOpenWriter(root.Volume, root.Gen)
				must(e)
				defer w.Close()
				must(w.Resize(int64(len(b))))
				for _, i := range op.Pages {
					lo := (i - 1) * 4096
					n, e = w.WriteAt(b[lo:lo+4096], int64(lo))
					must(e)
					if n != 4096 {
						t.Fatal("partial")
					}
				}
				type read struct {
					off, n int
					kind   string
				}
				var dirty, clean, mixed []read
				var keys []int
				for k := range w.dirty {
					keys = append(keys, int(k))
				}
				sort.Ints(keys)
				if len(keys) == 0 {
					t.Fatal("actual dirty blocks")
				}
				for _, k := range keys {
					off := k * block
					if off >= len(b) {
						continue
					}
					n := min(block, len(b)-off)
					dirty = append(dirty, read{off, n, "dirty"})
					if n >= 97 {
						dirty = append(dirty, read{off + 13, 83, "dirty-narrow"})
					}
				}
				for k := 0; k*block < len(b); k++ {
					if w.dirty[uint64(k)] == nil {
						off := k * block
						clean = append(clean, read{off, min(block, len(b)-off), "clean"})
						if len(clean) >= 12 {
							break
						}
					}
				}
				for _, k := range keys {
					if w.dirty[uint64(k+1)] == nil && (k+1)*block < len(b) {
						off := (k+1)*block - 16
						mixed = append(mixed, read{off, min(256, len(b)-off), "mixed"})
					}
				}
				if len(clean) == 0 || len(mixed) == 0 {
					t.Fatal("actual controls", len(clean), len(mixed))
				}
				compares := append(append(append([]read{}, dirty...), clean...), mixed...)
				compares = append(compares, read{len(b) - 3, 19, "EOF"}, read{len(b), 1, "empty-tail"}, read{0, 0, "empty-request"})
				for _, q := range compares {
					x, y := make([]byte, q.n), make([]byte, q.n)
					n, ea := w.readAtStock3764(x, int64(q.off))
					k, eb := w.ReadAt(y, int64(q.off))
					if n != k || !bytes.Equal(x, y) || !((ea == nil && eb == nil) || errors.Is(ea, io.EOF) && errors.Is(eb, io.EOF)) {
						t.Fatal("exact staged read", q, n, k, ea, eb)
					}
					if n > 0 && !bytes.Equal(y[:n], b[q.off:q.off+n]) {
						t.Fatal("actual target bytes", q)
					}
				}
				for _, arm := range []struct {
					name string
					qs   []read
				}{{"dirty", dirty}, {"ordinary", clean}, {"mixed", mixed}} {
					group, qs := arm.name, arm.qs
					var expectedWitness uint64
					haveWitness := false
					for rep := 0; rep < 4; rep++ {
						for _, stock := range []bool{rep%2 == 0, rep%2 != 0} {
							buf := make([]byte, block+256)
 volStoredReads3800.Store(0);volStoredBytes3800.Store(0)
 st := time.Now()
							var total int64
							checksum := uint64(0)
							for repeat := 0; repeat < 8; repeat++ {
								for _, q := range qs {
									var n int
									var e error
									if stock {
										n, e = w.readAtStock3764(buf[:q.n], int64(q.off))
									} else {
										n, e = w.ReadAt(buf[:q.n], int64(q.off))
									}
									must(e)
									if n != q.n {
										t.Fatal("short benchmark")
									}
									total += int64(n)
									checksum += uint64(buf[0]) + uint64(buf[n-1])
								}
							}
							if haveWitness && checksum != expectedWitness {
								t.Fatal("repeated witness", group)
							}
							expectedWitness = checksum
							haveWitness = true
							reads,stored:=volStoredReads3800.Load(),volStoredBytes3800.Load()
 if group=="dirty"{if stock&&reads==0||!stock&&reads!=0{t.Fatal("full dirty actual stored path",stock,reads,stored)}}
 t.Logf("actual %s block=%d arm=%s rep=%d stock=%t reads=%d bytes=%d storedReads=%d storedBytes=%d witness=%d",op.Target,block,group,rep,stock,8*len(qs),total,reads,stored,checksum)
 _=st
						}
					}
				}
				dst, e := w.Commit()
				must(e)
				must(w.Close())
				r, e := s.VolumeOpenReader(dst.Volume, dst.Gen)
				must(e)
				h := sha256.New()
				n64, e := io.Copy(h, io.NewSectionReader(r, 0, int64(len(b))))
				must(e)
				must(r.Close())
				if n64 != int64(len(b)) || fmt.Sprintf("%x", h.Sum(nil)) != op.TargetSHA {
					t.Fatal("actual final committed SHA")
				}
				z, e := s.Verify(true)
				must(e)
				if !z.OK() {
					t.Fatal(z.Issues)
				}
			})
		}
	}
}
