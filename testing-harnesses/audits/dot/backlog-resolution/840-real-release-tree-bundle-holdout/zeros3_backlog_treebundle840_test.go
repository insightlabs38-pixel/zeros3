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

func cpu840() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func existing840(s *Store, base *FileTreeRoot, plan []bundleChunkDesc) ([]bundleChunkDesc, []bundleChunkDesc, error) {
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
const expTreeMagic840 = "ZS3BFX40"

func importOwned840(s *Store, wire []byte) (*FileTreeRoot, error) {
	rb, raw, e := openRootBundle(bytes.NewReader(wire), expTreeMagic840)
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
	need, shared, e := existing840(s, base, stock)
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

func TestBacklogTreeBundle840(t *testing.T) {
	fixture := os.Getenv("ZEROS3_840_FIXTURE_ROOT")
	for _, pair := range [][2]string{{"1.5.5", "1.5.6"}, {"1.5.6", "1.5.7"}, {"1.5.5", "1.5.7"}} {
		t.Run(pair[0]+"-"+pair[1], func(t *testing.T) {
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
			if _, e = w.SyncDir(filepath.Join(fixture, "zstd-"+pair[0]), "", FileTreeSyncOptions{Checksum: true}); e != nil {
				t.Fatal(e)
			}
			base, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			srcDir := filepath.Join(dir, "source")
			if e = os.CopyFS(srcDir, os.DirFS(baseDir)); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(srcDir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			w, e = s.FileTreeOpen(base.Tree, base.Gen)
			if e != nil {
				t.Fatal(e)
			}
			edits, e := w.SyncDir(filepath.Join(fixture, "zstd-"+pair[1]), "", FileTreeSyncOptions{Checksum: true})
			if e != nil {
				t.Fatal(e)
			}
			target, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			targetRead, e := s.FileTreeOpenReader(target.Tree, target.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer targetRead.Close()
			wantDigest, e := targetRead.Digest()
			if e != nil {
				t.Fatal(e)
			}
			orig, e := s.ftNeeds(target, base)
			if e != nil {
				t.Fatal(e)
			}
			missing, shared, e := existing840(s, base, orig)
			if e != nil {
				t.Fatal(e)
			}
			sum := func(p []bundleChunkDesc) (total uint64) {
				for _, d := range p {
					total += uint64(d.length)
				}
				return
			}
			t.Logf("tree840 pair=%s:%s base_files=%d new_files=%d updated=%d created=%d removed=%d stock=%d stock_bytes=%d missing=%d missing_bytes=%d shared=%d shared_bytes=%d", pair[0], pair[1], base.Counts.Files, target.Counts.Files, edits.Updated, edits.Created, edits.Removed, len(orig), sum(orig), len(missing), sum(missing), len(shared), sum(shared))
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					k := (rep + j) % 2
					var out bytes.Buffer
					start := time.Now()
					cpu := cpu840()
					if k == 0 {
						if _, e = s.FileTreeBundleExport(target.Tree, target.Gen, base.Gen, &out); e != nil {
							t.Fatal(e)
						}
					} else {
						// Include the additional exact base scan and ordinary plan in timed sender.
						plan, e := s.ftNeeds(target, base)
						if e != nil {
							t.Fatal(e)
						}
						plan, _, e = existing840(s, base, plan)
						if e != nil || !slices.Equal(plan, missing) {
							t.Fatal("exact reduced plan", e)
						}
						if _, _, _, e = s.writeRootBundle(&out, expTreeMagic840, target.raw, base.Gen, base.Commitment(), plan); e != nil {
							t.Fatal(e)
						}
					}
					encWall, encCPU := time.Since(start), cpu840()-cpu
					rdDir := filepath.Join(dir, fmt.Sprintf("recv-%d-%d", rep, k))
					if e = os.CopyFS(rdDir, os.DirFS(baseDir)); e != nil {
						t.Fatal(e)
					}
					q, e := OpenStore(rdDir)
					if e != nil {
						t.Fatal(e)
					}
					start = time.Now()
					cpu = cpu840()
					var got *FileTreeRoot
					if k == 0 {
						res, e := q.FileTreeBundleImport(bytes.NewReader(out.Bytes()), false)
						if e != nil {
							t.Fatal(e)
						}
						got = res.Root
					} else {
						got, e = importOwned840(q, out.Bytes())
						if e != nil {
							t.Fatal(e)
						}
					}
					decWall, decCPU := time.Since(start), cpu840()-cpu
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
					dg, e := rr.Digest()
					if e != nil || dg != wantDigest {
						t.Fatal("reopened full tree digest", e)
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
					if e = os.RemoveAll(rdDir); e != nil {
						t.Fatal(e)
					}
					t.Logf("tree840 timing pair=%s:%s rep=%d mode=%d encoded_bytes=%d enc_cpu=%s enc_wall=%s dec_cpu=%s dec_wall=%s exact_root=%x", pair[0], pair[1], rep, k, out.Len(), encCPU, encWall, decCPU, decWall, got.Commitment())
				}
			}
		})
	}
}
