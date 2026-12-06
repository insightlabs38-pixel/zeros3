package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestMA185SignedPackedGet(t *testing.T) {
	for _, shape := range []string{"moderate", "raw"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := ma185Body(shape)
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
			if _, e = compactStore(dir, compactOptions{TargetBytes: 16 << 20, MinBytes: 256 << 10, Compress: shape != "raw", Layout: layoutLocality}); e != nil {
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
					start, end = 171, 8<<20+273
				}
				want := sha256.Sum256(body[start : end+1])
				for rep := range 7 {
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
					fmt.Printf("MA185SIGNED %s %t %d %d %d\n", shape, partial, rep, n, ns)
				}
			}
		})
	}
}
