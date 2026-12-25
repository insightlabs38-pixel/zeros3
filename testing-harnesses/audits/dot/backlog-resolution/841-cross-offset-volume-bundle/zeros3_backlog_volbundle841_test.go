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

func cpu841() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func existing841(s *Store, base *VolumeRoot, plan []bundleChunkDesc) ([]bundleChunkDesc, []bundleChunkDesc, error) {
	inv, e := s.volNeeds(base, nil)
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
const expTreeMagic841 = "ZS3BVX41"

func importOwned841(s *Store, wire []byte) (*VolumeRoot, error) {
	rb, raw, e := openRootBundle(bytes.NewReader(wire), expTreeMagic841)
	if e != nil {
		return nil, e
	}
	r, e := parseVolumeRoot(raw)
	if e != nil {
		return nil, e
	}
	if rb.baseGen == 0 || rb.baseGen >= r.Gen {
		return nil, fmt.Errorf("explicit older base required")
	}
	present, release, e := s.holdImport(volumeKind, r.Volume, r.Gen, r.commit, rb.baseGen, rb.baseCommit)
	if e != nil {
		return nil, e
	}
	if present {
		return nil, fmt.Errorf("fixture needs fresh exact receiver")
	}
	defer release()
	base, e := s.VolumeRootAt(r.Volume, rb.baseGen)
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
	stock, e := s.volNeeds(r, base)
	if e != nil {
		return nil, e
	}
	need, shared, e := existing841(s, base, stock)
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
	if _, e = s.volOpenView(r); e != nil {
		return nil, e
	}
	if e = s.volPublish(r, nil); e != nil {
		return nil, e
	}
	return r, nil
}

func TestBacklogVolBundle841(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_841_ROOT")
	names := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "elf116-corpus/rg-15.1.0.elf"}
	for f, name := range names {
		data, e := os.ReadFile(filepath.Join(root, name))
		if e != nil || len(data) < 5<<20 {
			t.Fatal(e)
		}
		fresh, e := os.ReadFile(filepath.Join(root, names[1-f]))
		if e != nil || len(fresh) < 1<<20 {
			t.Fatal(e)
		}
		baseData := data[:4<<20]
		for _, geom := range []int{4 << 10, 64 << 10} {
			t.Run(fmt.Sprintf("%d-%d", f, geom), func(t *testing.T) {
				dir := t.TempDir()
				baseDir := filepath.Join(dir, "base")
				s, e := OpenStore(baseDir)
				if e != nil {
					t.Fatal(e)
				}
				base, e := s.VolumeImport(bytes.NewReader(baseData), int64(len(baseData)), VolumeGeometry{Block: geom})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				for _, mode := range []string{"relocate", "fresh", "mixed"} {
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
						w, e := s.VolumeOpenWriter(base.Volume, base.Gen)
						if e != nil {
							t.Fatal(e)
						}
						next := bytes.Clone(baseData)
						var patch []byte
						switch mode {
						case "relocate":
							patch = baseData[:1<<20]
						case "fresh":
							patch = fresh[:1<<20]
						case "mixed":
							patch = append(bytes.Clone(baseData[:512<<10]), fresh[:512<<10]...)
						}
						copy(next[2<<20:3<<20], patch)
						if _, e = w.WriteAt(patch, 2<<20); e != nil {
							t.Fatal(e)
						}
						target, e := w.Commit()
						if e != nil {
							t.Fatal(e)
						}
						w.Close()
						expected := sha256.Sum256(next)
						d, r, e := s.VolumeDigest(target.Volume, target.Gen)
						if e != nil || d != expected || r.Commitment() != target.Commitment() {
							t.Fatal("exact original volume target", e)
						}
						orig, e := s.volNeeds(target, base)
						if e != nil {
							t.Fatal(e)
						}
						missing, shared, e := existing841(s, base, orig)
						if e != nil {
							t.Fatal(e)
						}
						sum := func(p []bundleChunkDesc) (v uint64) {
							for _, d := range p {
								v += uint64(d.length)
							}
							return
						}
						t.Logf("vol841 family=%d geom=%d mode=%s stock=%d stock_bytes=%d missing=%d missing_bytes=%d shared=%d shared_bytes=%d", f, geom, mode, len(orig), sum(orig), len(missing), sum(missing), len(shared), sum(shared))
						for rep := 0; rep < 2; rep++ {
							for j := 0; j < 2; j++ {
								k := (rep + j) % 2
								var out bytes.Buffer
								start := time.Now()
								cpu := cpu841()
								if k == 0 {
									if _, e = s.VolumeBundleExport(target.Volume, target.Gen, base.Gen, &out); e != nil {
										t.Fatal(e)
									}
								} else {
									plan, e := s.volNeeds(target, base)
									if e != nil {
										t.Fatal(e)
									}
									plan, _, e = existing841(s, base, plan)
									if e != nil || !slices.Equal(plan, missing) {
										t.Fatal("exact plan", e)
									}
									if _, _, _, e = s.writeRootBundle(&out, expTreeMagic841, target.raw, base.Gen, base.Commitment(), plan); e != nil {
										t.Fatal(e)
									}
								}
								encWall, encCPU := time.Since(start), cpu841()-cpu
								rdDir := filepath.Join(dir, fmt.Sprintf("recv-%s-%d-%d", mode, rep, k))
								if e = os.CopyFS(rdDir, os.DirFS(baseDir)); e != nil {
									t.Fatal(e)
								}
								q, e := OpenStore(rdDir)
								if e != nil {
									t.Fatal(e)
								}
								start = time.Now()
								cpu = cpu841()
								var got *VolumeRoot
								if k == 0 {
									res, e := q.VolumeBundleImport(bytes.NewReader(out.Bytes()), false)
									if e != nil {
										t.Fatal(e)
									}
									got = res.Root
								} else {
									got, e = importOwned841(q, out.Bytes())
									if e != nil {
										t.Fatal(e)
									}
								}
								decWall, decCPU := time.Since(start), cpu841()-cpu
								if got.Commitment() != target.Commitment() || got.Gen != target.Gen {
									t.Fatal("exact imported root")
								}
								if e = q.Close(); e != nil {
									t.Fatal(e)
								}
								q, e = OpenStore(rdDir)
								if e != nil {
									t.Fatal(e)
								}
								d, r, e := q.VolumeDigest(got.Volume, got.Gen)
								if e != nil || d != expected || r.Commitment() != target.Commitment() {
									t.Fatal("exact complete reopened volume", e)
								}
								old, br, e := q.VolumeDigest(base.Volume, base.Gen)
								if e != nil || old != sha256.Sum256(baseData) || br.Commitment() != base.Commitment() {
									t.Fatal("exact retained base", e)
								}
								if v, e := q.Verify(true); e != nil || !v.OK() {
									t.Fatal(e, v.Issues)
								}
								if e = q.Close(); e != nil {
									t.Fatal(e)
								}
								if e = os.RemoveAll(rdDir); e != nil {
									t.Fatal(e)
								}
								t.Logf("vol841 timing family=%d geom=%d mode=%s rep=%d variant=%d wire=%d enc_cpu=%s enc_wall=%s dec_cpu=%s dec_wall=%s target=%x", f, geom, mode, rep, k, out.Len(), encCPU, encWall, decCPU, decWall, got.Commitment())
							}
						}
					})
				}
			})
		}
	}
}
