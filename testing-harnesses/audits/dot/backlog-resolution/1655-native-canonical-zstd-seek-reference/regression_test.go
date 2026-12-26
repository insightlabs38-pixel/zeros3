package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type countedBody1655 struct {
	r io.ReaderAt
	n int64
}

func (c *countedBody1655) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.n += int64(n)
	return n, e
}

func TestBacklogNativeCanonicalSeek1655(t *testing.T) {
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
	for _, f := range []struct {
		name              string
		compressed, plain []byte
	}{{"public-alpine", raw, plain}, {"source-tar", other, tarbuf.Bytes()}} {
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
					if explicit {
						t.Fatal(e)
					}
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
			s.sealSegments()
			ok(s.Close())
			s, e = OpenStore(rootdir)
			ok(e)
			defer s.Close()
			_, orig, e := s.HeadObject("proof", "original")
			ok(e)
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
				cache := newRepReadCache(16 << 20)
				for _, warm := range []bool{false, true} {
					for _, off := range []int64{0, int64(len(f.compressed)) / 4, int64(len(f.compressed)) / 2, int64(len(f.compressed)) - 4096} {
						n := min(int64(4096), int64(len(f.compressed))-off)
						for trial := 0; trial < 3; trial++ {
							var before, after runtime.MemStats
							runtime.ReadMemStats(&before)
							start := time.Now()
							rawReader := s.newManifestReaderAt(orig)
							rawSelected := make([]byte, n)
							got, e := rawReader.ReadAt(rawSelected, off)
							ok(e)
							rawReader.close()
							rawns := time.Since(start).Nanoseconds()
							runtime.ReadMemStats(&after)
							rawalloc := after.TotalAlloc - before.TotalAlloc
							if int64(got) != n || !bytes.Equal(rawSelected, f.compressed[off:off+n]) {
								t.Fatal("raw native range")
							}
							sr := s.newRepSource(root.Descs, nil)
							pr := s.newManifestReaderAt(pm)
							counted := &countedBody1655{r: pr}
							env := &repEnv{Src: sr, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
								if id != plainSHA || size != int64(len(f.plain)) {
									return nil, fmt.Errorf("canonical identity")
								}
								return counted, nil
							}}
							if warm {
								env.Cache = cache
							}
							var out bytes.Buffer
							runtime.ReadMemStats(&before)
							start = time.Now()
							call, e := env.open(root.Rep)
							ok(e)
							reader, e := repRangeReader(call, off, n)
							ok(e)
							if reader == nil {
								t.Fatal("native seek missing")
							}
							ok(reader(&out))
							repns := time.Since(start).Nanoseconds()
							runtime.ReadMemStats(&after)
							repalloc := after.TotalAlloc - before.TotalAlloc
							if !bytes.Equal(out.Bytes(), rawSelected) {
								t.Fatal("persisted native canonical range mismatch", off)
							}
							t.Logf("seek1655 family=%s explicit=%s warm=%v off=%d trial=%d raw_ns=%d rep_ns=%d raw_alloc=%d rep_alloc=%d component_bytes=%d plain_requested=%d restarts=%d units=%d out_bytes=%d", f.name, labels[i], warm, off, trial, rawns, repns, rawalloc, repalloc, sr.stats.LogicalBytes, counted.n, sr.codec.Restarts, sr.codec.Units, sr.codec.OutBytes)
							sr.close()
							pr.close()
						}
					}
				}
			}
			deep, e := s.Verify(true)
			ok(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
