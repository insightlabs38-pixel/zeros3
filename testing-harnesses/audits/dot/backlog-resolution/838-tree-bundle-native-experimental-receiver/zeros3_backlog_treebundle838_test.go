package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu838() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func existing838(s *Store, base *FileTreeRoot, plan []bundleChunkDesc) ([]bundleChunkDesc, []bundleChunkDesc, error) {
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

// Experimental test-only magic, no production registration or compatibility change.
const expTreeMagic838 = "ZS3BFX38"

func importOwned838(s *Store, wire []byte) (*FileTreeRoot, error) {
	rb, raw, e := openRootBundle(bytes.NewReader(wire), expTreeMagic838)
	if e != nil {
		return nil, e
	}
	r, e := parseFileTreeRoot(raw)
	if e != nil {
		return nil, e
	}
	if rb.baseGen == 0 || rb.baseGen >= r.Gen {
		return nil, fmt.Errorf("explicit older base required")
	}
	present, release, e := s.holdImport(fileTreeKind, r.Tree, r.Gen, r.commit, rb.baseGen, rb.baseCommit)
	if e != nil {
		return nil, e
	}
	if present {
		return nil, fmt.Errorf("fixture needs fresh exact receiver")
	}
	defer release()
	base, e := s.FileTreeRootAt(r.Tree, rb.baseGen)
	if e != nil {
		return nil, e
	}
	if base.Commitment() != rb.baseCommit {
		return nil, fmt.Errorf("exact base")
	}
	defer s.beginOp()()
	var repaired int64
	got, _, e := rb.store(s, &repaired)
	if e != nil {
		return nil, e
	}
	if repaired != 0 {
		return nil, fmt.Errorf("unexpected repair in controlled fixture")
	}
	stock, e := s.ftNeeds(r, base)
	if e != nil {
		return nil, e
	}
	need, shared, e := existing838(s, base, stock)
	if e != nil {
		return nil, e
	}
	if !slices.Equal(need, got) {
		return nil, fmt.Errorf("experimental plan differs from exact inventory")
	}
	// The omitted descriptors are proved by reading ordinary retained native
	// bytes, not by trusting the supplied bundle or an existence check.
	for _, d := range shared {
		b, e := s.casRead(d.sha)
		if e != nil || len(b) != int(d.length) || sha256.Sum256(b) != d.sha {
			return nil, fmt.Errorf("exact base payload: %v", e)
		}
	}
	rd := &FileTreeReader{root: r, st: ftState{s: s}}
	if rd.st.view, e = s.ftOpenView(r); e != nil {
		return nil, e
	}
	if e = rd.Check(); e != nil {
		return nil, e
	}
	if e = s.ftPublish(r, nil); e != nil {
		return nil, e
	}
	return r, nil
}
func TestBacklogTreeBundle838(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_838_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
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
					missing, shared, e := existing838(s, base, orig)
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
					t.Logf("tree838 n=%d mode=%s edits=%d base_descs=%d stock=%d stock_bytes=%d missing=%d missing_bytes=%d shared=%d shared_bytes=%d target_descs=%d", n, mode, edits, len(known), len(orig), sum(orig), len(missing), sum(missing), len(shared), sum(shared), len(full))

					expectedDigest, e := targetRead.Digest()
					if e != nil {
						t.Fatal(e)
					}
					var wire [2][]byte
					for k := 0; k < 2; k++ {
						var out bytes.Buffer
						start := time.Now()
						cpu := cpu838()
						if k == 0 {
							if _, e = s.FileTreeBundleExport(target.Tree, target.Gen, base.Gen, &out); e != nil {
								t.Fatal(e)
							}
						} else {
							if _, _, _, e = s.writeRootBundle(&out, expTreeMagic838, target.raw, base.Gen, base.Commitment(), missing); e != nil {
								t.Fatal(e)
							}
						}
						elapsed := time.Since(start)
						cpu = cpu838() - cpu
						wire[k] = bytes.Clone(out.Bytes())
						t.Logf("tree838 wire n=%d mode=%s variant=%d bytes=%d encode_cpu=%s encode_wall=%s", n, mode, k, len(wire[k]), cpu, elapsed)
					}
					for k := 0; k < 2; k++ {
						rdDir := filepath.Join(dir, fmt.Sprintf("recv-%s-%d", mode, k))
						if e = os.CopyFS(rdDir, os.DirFS(baseDir)); e != nil {
							t.Fatal(e)
						}
						q, e := OpenStore(rdDir)
						if e != nil {
							t.Fatal(e)
						}
						start := time.Now()
						cpu := cpu838()
						var got *FileTreeRoot
						if k == 0 {
							res, e := q.FileTreeBundleImport(bytes.NewReader(wire[k]), false)
							if e != nil {
								t.Fatal(e)
							}
							got = res.Root
						} else {
							got, e = importOwned838(q, wire[k])
							if e != nil {
								t.Fatal(e)
							}
						}
						elapsed := time.Since(start)
						cpu = cpu838() - cpu
						if got.Gen != target.Gen || got.Commitment() != target.Commitment() {
							t.Fatal("exact imported target")
						}
						if e = q.Close(); e != nil {
							t.Fatal(e)
						}
						q, e = OpenStore(rdDir)
						if e != nil {
							t.Fatal(e)
						}
						rr, e := q.FileTreeOpenReader(got.Tree, got.Gen)
						if e != nil {
							t.Fatal(e)
						}
						digest, e := rr.Digest()
						if e != nil || digest != expectedDigest {
							t.Fatal("exact full reopened target", e)
						}
						if e = rr.Check(); e != nil {
							t.Fatal(e)
						}
						rr.Close()
						if v, e := q.Verify(true); e != nil || !v.OK() {
							t.Fatal(e, v.Issues)
						}
						if e = q.Close(); e != nil {
							t.Fatal(e)
						}
						t.Logf("tree838 receive n=%d mode=%s variant=%d bytes=%d decode_cpu=%s decode_wall=%s target=%x", n, mode, k, len(wire[k]), cpu, elapsed, got.Commitment())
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
