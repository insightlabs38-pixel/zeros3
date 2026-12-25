package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu836() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func existing836(s *Store, base *FileTreeRoot, plan []bundleChunkDesc) ([]bundleChunkDesc, []bundleChunkDesc, error) {
	inv, e := s.ftNeeds(base, nil)
	if e != nil {
		return nil, nil, e
	}
	// Both ordinary native descriptor vectors are canonical digest order.
	// Retain only exact missing descriptors (including length identity), no unverified inference.
	var missing, shared []bundleChunkDesc
	j := 0
	for _, d := range plan {
		for j < len(inv) && bytes.Compare(inv[j].sha[:], d.sha[:]) < 0 {
			j++
		}
		if j < len(inv) && inv[j].sha == d.sha {
			if inv[j].length != d.length {
				return nil, nil, fmt.Errorf("native length identity")
			}
			shared = append(shared, d)
		} else {
			missing = append(missing, d)
		}
	}
	return missing, shared, nil
}
func TestBacklogTreeBundle836(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_836_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	for _, n := range []int{64, 512} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			baseDir := filepath.Join(dir, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < n; i++ {
				off := (i * 17389) % (len(raw) - 65536)
				if e = w.Apply(&FileTreeOp{Op: "write", Path: fmt.Sprintf("file%05d", i), Data: raw[off : off+65536]}); e != nil {
					t.Fatal(e)
				}
			}
			base, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, mode := range []string{"clone", "fresh", "mixed"} {
				t.Run(mode, func(t *testing.T) {
					dst := filepath.Join(dir, mode)
					if e = os.CopyFS(dst, os.DirFS(baseDir)); e != nil {
						t.Fatal(e)
					}
					s, e := OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					w, e := s.FileTreeOpen(base.Tree, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					edits := n / 8
					for i := 0; i < edits; i++ {
						path := fmt.Sprintf("added%05d", i)
						if mode == "clone" || mode == "mixed" && i%2 == 0 {
							if e = w.Apply(&FileTreeOp{Op: "clone", Path: fmt.Sprintf("file%05d", (i*13)%n), To: path}); e != nil {
								t.Fatal(e)
							}
						} else {
							off := (i*23333 + 77113) % (len(raw) - 65536)
							if e = w.Apply(&FileTreeOp{Op: "write", Path: path, Data: raw[off : off+65536]}); e != nil {
								t.Fatal(e)
							}
						}
					}
					target, e := w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					w.Close()
					baseRead, e := s.FileTreeOpenReader(base.Tree, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer baseRead.Close()
					targetRead, e := s.FileTreeOpenReader(target.Tree, target.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer targetRead.Close()
					orig, e := s.ftNeeds(target, base)
					if e != nil {
						t.Fatal(e)
					}
					full, e := s.ftNeeds(target, nil)
					if e != nil {
						t.Fatal(e)
					}
					missing, shared, e := existing836(s, base, orig)
					if e != nil {
						t.Fatal(e)
					}
					known, e := s.ftNeeds(base, nil)
					if e != nil {
						t.Fatal(e)
					}
					// Independent inventory union oracle. Omitted descriptors all read and SHA-proven in the closed base clone, not merely present in the source target.
					b, e := OpenStore(baseDir)
					if e != nil {
						t.Fatal(e)
					}
					baseSet := map[[32]byte]uint32{}
					for _, d := range known {
						baseSet[d.sha] = d.length
					}
					for _, d := range shared {
						data, e := b.casRead(d.sha)
						if e != nil || len(data) != int(d.length) || sha256.Sum256(data) != d.sha {
							t.Fatal("exact base retained bytes", e)
						}
					}
					b.Close()
					union := map[[32]byte]uint32{}
					for sha, l := range baseSet {
						union[sha] = l
					}
					for _, d := range missing {
						if l, ok := union[d.sha]; ok && l != d.length {
							t.Fatal("length")
						}
						union[d.sha] = d.length
					}
					for _, d := range full {
						if union[d.sha] != d.length {
							t.Fatal("missing target descriptor")
						}
					}
					sum := func(p []bundleChunkDesc) (total uint64) {
						for _, d := range p {
							total += uint64(d.length)
						}
						return
					}
					t.Logf("tree836 n=%d mode=%s edits=%d base_descs=%d stock=%d stock_bytes=%d missing=%d missing_bytes=%d shared=%d shared_bytes=%d target_descs=%d", n, mode, edits, len(known), len(orig), sum(orig), len(missing), sum(missing), len(shared), sum(shared), len(full))
					for rep := 0; rep < 5; rep++ {
						for j := 0; j < 2; j++ {
							kind := (rep + j) % 2
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							cpu := cpu836()
							got, e := s.ftNeeds(target, base)
							if e != nil {
								t.Fatal(e)
							}
							if kind == 1 {
								got, _, e = existing836(s, base, got)
								if e != nil {
									t.Fatal(e)
								}
							}
							elapsed := time.Since(at)
							cpu = cpu836() - cpu
							runtime.ReadMemStats(&z)
							expected := orig
							if kind == 1 {
								expected = missing
							}
							if len(got) != len(expected) {
								t.Fatal("plan count")
							}
							for i := range got {
								if got[i] != expected[i] {
									t.Fatal("exact plan")
								}
							}
							t.Logf("tree836 timing n=%d mode=%s rep=%d variant=%d alloc=%d cpu=%s wall=%s", n, mode, rep, kind, z.TotalAlloc-a.TotalAlloc, cpu, elapsed)
						}
					}
					if e = targetRead.Check(); e != nil {
						t.Fatal(e)
					}
					// Complete actual native target bytes are read and hashed by deep verification.
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
				})
			}
		})
	}
}
