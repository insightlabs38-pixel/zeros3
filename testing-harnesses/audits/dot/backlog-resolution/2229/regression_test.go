package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path"
	"runtime"
	"sync"
	"testing"
	"time"
)

const spoolLimit2229 = 256 << 20

type spoolWriter2229 struct {
	w io.Writer
	n int64
}

func (w *spoolWriter2229) Write(p []byte) (int, error) {
	if int64(len(p)) > spoolLimit2229-w.n {
		return 0, errRepLimit
	}
	n, e := w.w.Write(p)
	w.n += int64(n)
	return n, e
}
func spoolLayer2229(ctx context.Context, c *ociClient, f *ociFile, mt string, want [32]byte, out *os.File) (n int64, sha [32]byte, err error) {
	pr, pw := io.Pipe()
	done := make(chan error, 1)
	wire := sha256.New()
	go func() { e := c.stream(ctx, f, 0, f.size, io.MultiWriter(pw, wire)); pw.CloseWithError(e); done <- e }()
	decoded := sha256.New()
	dst := &spoolWriter2229{w: io.MultiWriter(out, decoded)}
	if mt == "gzip" {
		var z *gzip.Reader
		z, err = gzip.NewReader(pr)
		if err == nil {
			_, err = io.Copy(dst, z)
			err = cmpErr(err, z.Close())
		}
	} else {
		lim := repZstdLimits()
		lim.MaxFrameDecoded = spoolLimit2229
		lim.MaxTotalDecoded = spoolLimit2229
		_, err = repZSDecodePlain(pr, dst, lim)
	}
	pr.CloseWithError(err)
	senderr := <-done
	if err != nil {
		return 0, sha, err
	}
	if senderr != nil {
		return 0, sha, senderr
	}
	if [32]byte(wire.Sum(nil)) != want {
		return 0, sha, fmt.Errorf("compressed descriptor identity")
	}
	return dst.n, [32]byte(decoded.Sum(nil)), nil
}
func TestBacklogNativeOCISpool2229(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	raw, e := os.ReadFile(root + ".tar")
	must(e)
	want := sha256.Sum256(raw)
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2229", SecretAccessKey: "NativeOCIPrivateSpool"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	rt, e := s.FileTreeCreate()
	must(e)
	for _, c := range []struct{ p, mt string }{{"/tmp/zs-resume/studies/2229/layer.tar.gz", "gzip"}, {root + ".zst", "zstd"}} {
		t.Run(c.mt, func(t *testing.T) {
			compressed, e := os.ReadFile(c.p)
			must(e)
			sum := sha256.Sum256(compressed)
			name := ociBlobDir + fmt.Sprintf("%x", sum)
			ap, e := s.FileTreeApply(rt.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
				if e := fn(1, &FileTreeOp{Op: "mkdir", Path: path.Dir(name), All: true}); e != nil {
					return e
				}
				return fn(2, &FileTreeOp{Op: "put", Path: name, Data: compressed})
			})
			must(e)
			cli, e := newOCIClient(ociConfig{Peer: peer, Tree: rt.Tree, Dir: t.TempDir(), CacheBytes: 0, Log: io.Discard})
			must(e)
			blob, e := cli.blob(ctx, ap.Root.Gen, sum, false)
			must(e)
			defer blob.close()
			if blob.file == nil {
				t.Fatal("no exact raw blob")
			}
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					arm := (j + rep) % 2
					if c.mt == "zstd" && arm == 0 {
						continue
					}
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					peak := before.HeapAlloc
					stop := make(chan struct{})
					var wg sync.WaitGroup
					wg.Add(1)
					go func() {
						defer wg.Done()
						tk := time.NewTicker(time.Millisecond)
						defer tk.Stop()
						for {
							select {
							case <-stop:
								return
							case <-tk.C:
								var m runtime.MemStats
								runtime.ReadMemStats(&m)
								peak = max(peak, m.HeapAlloc)
							}
						}
					}()
					start := time.Now()
					var r io.ReaderAt
					var n int64
					var digest [32]byte
					var tmp *os.File
					if arm == 0 {
						f, e := cli.inflate(ctx, blob.file)
						must(e)
						r = bytes.NewReader(f.data)
						n = f.size
						digest = sha256.Sum256(f.data)
					} else {
						tmp, e = os.CreateTemp(t.TempDir(), "layer-*")
						must(e)
						n, digest, e = spoolLayer2229(ctx, cli, blob.file, c.mt, sum, tmp)
						must(e)
						r = tmp
					}
					elapsed := time.Since(start)
					close(stop)
					wg.Wait()
					runtime.ReadMemStats(&after)
					peak = max(peak, after.HeapAlloc)
					if n != int64(len(raw)) || digest != want {
						t.Fatal("actual exact decoded layer", n, digest)
					}
					tr := tar.NewReader(io.NewSectionReader(r, 0, n))
					ref := tar.NewReader(bytes.NewReader(raw))
					files := 0
					for {
						a, e := tr.Next()
						b, re := ref.Next()
						if e == io.EOF && re == io.EOF {
							break
						}
						must(e)
						must(re)
						if a.Name != b.Name || a.Typeflag != b.Typeflag || a.Size != b.Size {
							t.Fatal("tar entry")
						}
						if a.Typeflag == tar.TypeReg {
							h, z := sha256.New(), sha256.New()
							_, e = io.Copy(h, tr)
							must(e)
							_, e = io.Copy(z, ref)
							must(e)
							if !bytes.Equal(h.Sum(nil), z.Sum(nil)) {
								t.Fatal("file content", a.Name)
							}
							files++
						}
					}
					if tmp != nil {
						must(tmp.Close())
					}
					t.Logf("actual %s arm=%d rep=%d wire=%d decoded=%d files=%d heap_extra=%d allocation=%d wall=%s", c.mt, arm, rep, len(compressed), n, files, peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
				}
			}
		})
	}
}
