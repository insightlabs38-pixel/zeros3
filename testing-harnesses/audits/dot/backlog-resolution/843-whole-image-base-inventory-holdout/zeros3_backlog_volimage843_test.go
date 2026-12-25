package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu843() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func existing843(s *Store, base *VolumeRoot, plan []bundleChunkDesc) ([]bundleChunkDesc, []bundleChunkDesc, error) {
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
const expTreeMagic843 = "ZS3BVX43"

func importOwned843(s *Store, wire []byte) (*VolumeRoot, error) {
	rb, raw, e := openRootBundle(bytes.NewReader(wire), expTreeMagic843)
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
	need, shared, e := existing843(s, base, stock)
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

const imageSize843 = 96 << 20

func openImage843(t *testing.T, root, name string) (*os.File, *gzip.Reader) {
	t.Helper()
	f, e := os.Open(filepath.Join(root, "ext94/exact-image-cache", name+".ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := gzip.NewReader(f)
	if e != nil {
		f.Close()
		t.Fatal(e)
	}
	return f, gz
}
func TestBacklogVolImage843(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_843_ROOT")
	expected := map[string]string{"imageA": "4a776fc04c94d49afdbd211d4812a02dc6ad2f3c993e5e3f0adc22bf57791896", "imageB": "9ebd05b26b2c45c15b38a242930f82958255c654f7b7c721ba79267bc001f858", "a1": "31ac35296a15f84ca95bebf89092ea869c9823accf3c749c07410c91387ea2ba"}
	for _, geom := range []int{4096, 65536} {
		t.Run(fmt.Sprint(geom), func(t *testing.T) {
			dir := t.TempDir()
			baseDir := filepath.Join(dir, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			f, gz := openImage843(t, root, "imageA")
			h := sha256.New()
			base, e := s.VolumeImport(io.TeeReader(gz, h), imageSize843, VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			var end [1]byte
			if n, e := gz.Read(end[:]); n != 0 || e != io.EOF {
				t.Fatal("exact gzip end", n, e)
			}
			gz.Close()
			f.Close()
			if fmt.Sprintf("%x", h.Sum(nil)) != expected["imageA"] {
				t.Fatal("pinned image A SHA")
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, name := range []string{"a1", "imageB"} {
				t.Run(name, func(t *testing.T) {
					dst := filepath.Join(dir, name)
					if e = os.CopyFS(dst, os.DirFS(baseDir)); e != nil {
						t.Fatal(e)
					}
					s, e := OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close(); os.RemoveAll(dst) }()
					read, e := s.VolumeOpenReader(base.Volume, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					w, e := s.VolumeOpenWriter(base.Volume, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					f, gz := openImage843(t, root, name)
					h := sha256.New()
					a := make([]byte, 1<<20)
					b := make([]byte, len(a))
					changed := 0
					for off := 0; off < imageSize843; off += len(a) {
						if n, e := read.ReadAt(a, int64(off)); e != nil || n != len(a) {
							t.Fatal("native base read", e, n)
						}
						if _, e = io.ReadFull(gz, b); e != nil {
							t.Fatal(e)
						}
						h.Write(b)
						for j := 0; j < len(a); j += geom {
							if !bytes.Equal(a[j:j+geom], b[j:j+geom]) {
								if n, e := w.WriteAt(b[j:j+geom], int64(off+j)); e != nil || n != geom {
									t.Fatal("actual changed block", e, n)
								}
								changed++
							}
						}
					}
					read.Close()
					if n, e := gz.Read(end[:]); n != 0 || e != io.EOF {
						t.Fatal("exact gzip end", n, e)
					}
					gz.Close()
					f.Close()
					if fmt.Sprintf("%x", h.Sum(nil)) != expected[name] {
						t.Fatal("pinned target image SHA")
					}
					target, e := w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					w.Close()
					digest, r, e := s.VolumeDigest(target.Volume, target.Gen)
					if e != nil || fmt.Sprintf("%x", digest) != expected[name] || r.Commitment() != target.Commitment() {
						t.Fatal("exact original image", e)
					}
					stock, e := s.volNeeds(target, base)
					if e != nil {
						t.Fatal(e)
					}
					missing, shared, e := existing843(s, base, stock)
					if e != nil {
						t.Fatal(e)
					}
					sum := func(p []bundleChunkDesc) (v uint64) {
						for _, d := range p {
							v += uint64(d.length)
						}
						return
					}
					t.Logf("image843 geom=%d target=%s changed_blocks=%d stock=%d stock_bytes=%d missing=%d missing_bytes=%d shared=%d shared_bytes=%d", geom, name, changed, len(stock), sum(stock), len(missing), sum(missing), len(shared), sum(shared))
					for rep := 0; rep < 2; rep++ {
						for j := 0; j < 2; j++ {
							k := (rep + j) % 2
							var out bytes.Buffer
							start := time.Now()
							cpu := cpu843()
							if k == 0 {
								if _, e = s.VolumeBundleExport(target.Volume, target.Gen, base.Gen, &out); e != nil {
									t.Fatal(e)
								}
							} else {
								plan, e := s.volNeeds(target, base)
								if e != nil {
									t.Fatal(e)
								}
								plan, _, e = existing843(s, base, plan)
								if e != nil || !slices.Equal(plan, missing) {
									t.Fatal("exact plan", e)
								}
								if _, _, _, e = s.writeRootBundle(&out, expTreeMagic843, target.raw, base.Gen, base.Commitment(), plan); e != nil {
									t.Fatal(e)
								}
							}
							encWall, encCPU := time.Since(start), cpu843()-cpu
							rdDir := filepath.Join(dir, fmt.Sprintf("recv-%s-%d-%d", name, rep, k))
							if e = os.CopyFS(rdDir, os.DirFS(baseDir)); e != nil {
								t.Fatal(e)
							}
							q, e := OpenStore(rdDir)
							if e != nil {
								t.Fatal(e)
							}
							start = time.Now()
							cpu = cpu843()
							var got *VolumeRoot
							if k == 0 {
								res, e := q.VolumeBundleImport(bytes.NewReader(out.Bytes()), false)
								if e != nil {
									t.Fatal(e)
								}
								got = res.Root
							} else {
								got, e = importOwned843(q, out.Bytes())
								if e != nil {
									t.Fatal(e)
								}
							}
							decWall, decCPU := time.Since(start), cpu843()-cpu
							if got.Commitment() != target.Commitment() || got.Gen != target.Gen {
								t.Fatal("exact target root")
							}
							if e = q.Close(); e != nil {
								t.Fatal(e)
							}
							q, e = OpenStore(rdDir)
							if e != nil {
								t.Fatal(e)
							}
							d, r, e := q.VolumeDigest(got.Volume, got.Gen)
							if e != nil || fmt.Sprintf("%x", d) != expected[name] || r.Commitment() != target.Commitment() {
								t.Fatal("exact complete reopened target", e)
							}
							old, br, e := q.VolumeDigest(base.Volume, base.Gen)
							if e != nil || fmt.Sprintf("%x", old) != expected["imageA"] || br.Commitment() != base.Commitment() {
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
							t.Logf("image843 timing geom=%d target=%s rep=%d mode=%d wire=%d enc_cpu=%s enc_wall=%s dec_cpu=%s dec_wall=%s root=%x", geom, name, rep, k, out.Len(), encCPU, encWall, decCPU, decWall, got.Commitment())
						}
					}
				})
			}
		})
	}
}
