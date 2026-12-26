package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type countedBody1676 struct {
	r io.ReaderAt
	n int64
}

func (c *countedBody1676) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.n += int64(n)
	return n, e
}

func TestBacklogZstdRangeScope1676(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZEROS3_1596_FIXTURES")
	stem := "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	raw, e := os.ReadFile(filepath.Join(dir, stem+".zst"))
	ok(e)
	plain, e := os.ReadFile(filepath.Join(dir, stem+".tar"))
	ok(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != stem || fmt.Sprintf("%x", sha256.Sum256(plain)) != "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("public original identity")
	}
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	var tarbuf bytes.Buffer
	tw := tar.NewWriter(&tarbuf)
	ok(tw.WriteHeader(&tar.Header{Name: "zeros3.go", Size: int64(len(source)), Mode: 0644, Typeflag: tar.TypeReg}))
	_, e = tw.Write(source)
	ok(e)
	ok(tw.Close())
	cmd := exec.Command("zstd", "-q", "-c", "-3")
	cmd.Stdin = bytes.NewReader(tarbuf.Bytes())
	other, e := cmd.Output()
	ok(e)
	// Single actual compressed stream with random first block and a strongly
	// repeated real source tail to induce nonmodel then model-coded blocks.
	mix := make([]byte, 128<<10)
	_, _ = rand.New(rand.NewSource(1676)).Read(mix)
	mix = append(mix, bytes.Repeat(source[:512<<10], 5)...)
	cmd = exec.Command("zstd", "-q", "-c", "-3")
	cmd.Stdin = bytes.NewReader(mix)
	mixed, e := cmd.Output()
	ok(e)
	for _, f := range []struct {
		name              string
		compressed, plain []byte
	}{{"public-alpine", raw, plain}, {"source-tar", other, tarbuf.Bytes()}, {"mixed-raw-model", mixed, mix}} {
		t.Run(f.name, func(t *testing.T) {
			rootdir := t.TempDir()
			plainSHA, rawSHA := sha256.Sum256(f.plain), sha256.Sum256(f.compressed)
			receiptDir := t.TempDir()
			s, e := OpenStore(rootdir)
			ok(e)
			ok(s.CreateBucket("proof"))
			_, e = s.PutObject("proof", "original", f.compressed, "", nil)
			ok(e)
			_, e = s.PutObject("proof", "plain", f.plain, "", nil)
			ok(e)
			_, man, e := s.HeadObject("proof", "original")
			ok(e)
			var roots []string
			var labels []string
			for _, explicit := range []bool{false, true} {
				canon := &repCanon{}
				begin := time.Now()
				rr, _, e := s.repConstructOpt(man, nil, nil, 0, true, nil, canon, explicit)
				if e != nil {
					canon.close()
					t.Logf("seek1655 family=%s explicit=%v not admitted: %v", f.name, explicit, e)
					continue
				}
				if canon.File == nil || canon.SHA != plainSHA || canon.Size != int64(len(f.plain)) {
					t.Fatal("actual canonical body")
				}
				wire, e := rr.marshal()
				ok(e)
				receipt := filepath.Join(receiptDir, fmt.Sprintf("root-%v", explicit))
				ok(os.WriteFile(receipt, wire, 0600))
				roots = append(roots, receipt)
				labels = append(labels, fmt.Sprint(explicit))
				t.Logf("seek1655 family=%s explicit=%v root_wire=%d build_proof_ns=%d", f.name, explicit, len(wire), time.Since(begin).Nanoseconds())
				canon.close()
			}
			if len(roots) == 0 {
				t.Fatal("neither bounded native builder admitted")
			}
			s.sealSegments()
			ok(s.Close())
			s, e = OpenStore(rootdir)
			ok(e)
			defer s.Close()
			_, orig, e := s.HeadObject("proof", "original")
			ok(e)
			if orig.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(f.compressed)) || orig.TotalLength != int64(len(f.compressed)) {
				t.Fatal("persisted original identity")
			}
			_, pm, e := s.HeadObject("proof", "plain")
			ok(e)
			for i, receipt := range roots {
				wire, e := os.ReadFile(receipt)
				ok(e)
				root, e := unmarshalRepRoot(wire)
				ok(e)
				checkFull := func() {
					sr := s.newRepSource(root.Descs, nil)
					defer sr.close()
					pr := s.newManifestReaderAt(pm)
					defer pr.close()
					env := &repEnv{Src: sr, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
						if id != plainSHA || size != int64(len(f.plain)) {
							return nil, fmt.Errorf("canonical identity")
						}
						return pr, nil
					}}
					n, sum, e := env.reconstruct(root.Rep, io.Discard)
					ok(e)
					if n != int64(len(f.compressed)) || sum != rawSHA {
						t.Fatal("persisted exact native proof")
					}
				}
				checkFull()
				// Separate parsed authenticated seeker from request-local source.
				// Both arms call the exact same underlying native decoder except
				// for candidate range scoping. Keep its table source live.
				ps := s.newRepSource(root.Descs, nil)
				pr := s.newManifestReaderAt(pm)
				pe := &repEnv{Src: ps, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
					if id != plainSHA || size != int64(len(f.plain)) {
						return nil, fmt.Errorf("identity")
					}
					return pr, nil
				}}
				pc, e := pe.open(root.Rep)
				ok(e)
				sk, e := repSeekerOf(pc)
				ok(e)
				z, yes := sk.(*zsSeek)
				if !yes {
					t.Fatal("native zstd seeker", sk)
				}
				type request struct {
					off, n int64
					kind   string
				}
				reqs := []request{{0, 4096, "first"}, {int64(len(f.compressed)) / 2, 4096, "middle"}, {int64(len(f.compressed)) - 4096, 4096, "tail"}, {0, min(int64(128<<10), int64(len(f.compressed))), "wide"}}
				targets := 0
				for j, g := range z.segs {
					if g.block < 0 || z.s.Frames[g.frame].Blocks[g.block].Model {
						continue
					}
					later := false
					for k := j + 1; k < len(z.segs) && z.segs[k].frame == g.frame; k++ {
						x := z.segs[k]
						if x.block >= 0 && z.s.Frames[x.frame].Blocks[x.block].Model && z.s.Frames[x.frame].Blocks[x.block].NSeq > 0 {
							later = true
							break
						}
					}
					if later && g.n > 3 && targets < 3 {
						reqs = append(reqs, request{g.off, min(g.n, 4096), "explicit-before-model"})
						targets++
					}
				}
				t.Logf("scope1676 family=%s explicit=%s mixed_targets=%d", f.name, labels[i], targets)
				for _, q := range reqs {
					if q.off < 0 || q.off+q.n > int64(len(f.compressed)) {
						continue
					}
					for trial, stock := range []bool{true, false, false, true} {
						sr := s.newRepSource(root.Descs, nil)
						br := s.newManifestReaderAt(pm)
						counted := &countedBody1676{r: br}
						env := &repEnv{Src: sr, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
							if id != plainSHA || size != int64(len(f.plain)) {
								return nil, fmt.Errorf("canonical identity")
							}
							return counted, nil
						}}
						call := env.call(root.Rep, pc.Rep, 1, nil, nil)
						var out bytes.Buffer
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						if stock {
							e = z.readRangeStock1676(call, q.off, q.n, &out)
						} else {
							e = z.readRange(call, q.off, q.n, &out)
						}
						ok(e)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&after)
						if !bytes.Equal(out.Bytes(), f.compressed[q.off:q.off+q.n]) {
							t.Fatal("exact range", q, stock)
						}
						t.Logf("scope1676 family=%s explicit=%s kind=%s off=%d n=%d trial=%d stock=%v ns=%d alloc=%d plain=%d units=%d out=%d", f.name, labels[i], q.kind, q.off, q.n, trial, stock, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, counted.n, sr.codec.Units, sr.codec.OutBytes)
						sr.close()
						br.close()
					}
				}
				ps.close()
				pr.close()
			}
			deep, e := s.Verify(true)
			ok(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
