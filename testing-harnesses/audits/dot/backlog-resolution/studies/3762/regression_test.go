package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

var volStoredReads3762, volStoredBytes3762 atomic.Uint64

func TestBacklogNativeCheckpointCoalescing3762(t *testing.T) {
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
		SourceSize     int64  `json:"source_size"`
		TargetSize     int64  `json:"target_size"`
		Pages          []int
	}
	must(json.Unmarshal(raw, &ops))
	if len(ops) != 2 {
		t.Fatal("actual checkpoint groups")
	}
	base := "/workspace/scratch/59970b1bf780/zs-wal3747"
	for _, op := range ops {
		for _, block := range []int{4096, 16384, 65536} {
			t.Run(fmt.Sprintf("%s-%d", op.Target, block), func(t *testing.T) {
				a, e := os.ReadFile(filepath.Join(base, op.Source, "db.sqlite"))
				must(e)
				b, e := os.ReadFile(filepath.Join(base, op.Target, "db.sqlite"))
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(a)) != op.SourceSHA || fmt.Sprintf("%x", sha256.Sum256(b)) != op.TargetSHA || int64(len(a)) != op.SourceSize || int64(len(b)) != op.TargetSize {
					t.Fatal("actual db source")
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				w, e := s.volumeCreateWriter(int64(len(a)), VolumeGeometry{Block: block})
				must(e)
				n, e := w.WriteAt(a, 0)
				must(e)
				if n != len(a) {
					t.Fatal("source write")
				}
				root, e := w.Commit()
				must(e)
				must(w.Close())
				for _, merged := range []bool{false, true} {
					fork, e := s.VolumeFork(root.Volume, root.Gen)
					must(e)
					w, e := s.VolumeOpenWriter(fork.Volume, fork.Gen)
					must(e)
					must(w.Resize(int64(len(b))))
					volStoredReads3762.Store(0)
					volStoredBytes3762.Store(0)
					start := time.Now()
					calls, total := 0, 0
					for i := 0; i < len(op.Pages); {
						j := i + 1
						if merged {
							for j < len(op.Pages) && op.Pages[j] == op.Pages[j-1]+1 {
								j++
							}
						}
						lo, hi := (op.Pages[i]-1)*4096, op.Pages[j-1]*4096
						if lo < 0 || hi > len(b) {
							t.Fatal("actual page coverage")
						}
						n, e := w.WriteAt(b[lo:hi], int64(lo))
						must(e)
						if n != hi-lo {
							t.Fatal("page group partial")
						}
						calls++
						total += n
						i = j
					}
					spent := time.Since(start)
					reads, bytes := volStoredReads3762.Load(), volStoredBytes3762.Load()
					target, e := w.Commit()
					must(e)
					must(w.Close())
					r, e := s.VolumeOpenReader(target.Volume, target.Gen)
					must(e)
					h := sha256.New()
					n64, e := io.Copy(h, io.NewSectionReader(r, 0, int64(len(b))))
					must(e)
					must(r.Close())
					if n64 != int64(len(b)) || fmt.Sprintf("%x", h.Sum(nil)) != op.TargetSHA {
						t.Fatal("native checkpoint exact target")
					}
					t.Logf("actual checkpoint=%s native block=%d coalesced=%t calls=%d logical writes=%d precommit readStored calls=%d bytes=%d staging=%s", op.Target, block, merged, calls, total, reads, bytes, spent)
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
