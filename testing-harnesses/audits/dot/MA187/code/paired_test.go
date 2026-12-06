package main

import (
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func ma187ReadBody(t *testing.T, shape string) []byte {
	t.Helper()
	if shape == "zero" {
		return make([]byte, 32<<20)
	}
	if shape == "sparse" {
		b, e := os.ReadFile(os.Getenv("LR124_SPARSE"))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	f, e := os.Open(filepath.Join(os.Getenv("LR119_CORPUS"), "curl-8.13.0.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	b, e := io.ReadAll(g)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestMA187SignedPaired(t *testing.T) {
	for _, shape := range []string{"zero", "sparse", "curl-tar"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := ma187ReadBody(t, shape)
			func() {
				prev := directPackMinBytes
				directPackMinBytes = 1 << 60
				defer func() { directPackMinBytes = prev }()
				if _, e = s.PutObject("b", "packed", body, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = compactStore(dir, compactOptions{TargetBytes: 16 << 20, MinBytes: 256 << 10, Compress: shape != "curl-tar", Layout: layoutLocality}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			c, stop := newDF20Client(t, s, 1)
			defer stop()
			for _, partial := range []bool{false, true} {
				start, end := 0, len(body)-1
				if partial {
					start, end = 333, len(body)-147
				}
				want := sha256.Sum256(body[start : end+1])
				for rep := range 14 {
					mode := 0
					if rep >= 2 {
						i := rep - 2
						mode = (i + i/3) % 3
					}
					ma187PairMode.Store(int32(mode))
					req, e := http.NewRequest("GET", c.base+"/b/packed", nil)
					if e != nil {
						t.Fatal(e)
					}
					if partial {
						req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
					}
					signTestRequest(t, req, c.signer, req.URL.Path, req.URL.RawQuery, nil, time.Now(), nil)
					at := time.Now()
					res, e := c.http.Do(req)
					if e != nil {
						t.Fatal(e)
					}
					h := sha256.New()
					n, e := io.Copy(h, res.Body)
					res.Body.Close()
					ns := time.Since(at).Nanoseconds()
					var got [32]byte
					h.Sum(got[:0])
					status := 200
					if partial {
						status = 206
					}
					if e != nil || res.StatusCode != status || got != want || n != int64(end-start+1) {
						t.Fatal("signed read differs", e, res.StatusCode, n)
					}
					if rep >= 2 {
						fmt.Printf("MA187PAIRED %s %t %d %d %d %d\n", shape, partial, rep, mode, n, ns)
					}
				}
			}
		})
	}
}
