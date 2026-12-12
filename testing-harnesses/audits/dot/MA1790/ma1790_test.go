//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type ma1790Reader struct {
	r io.Reader
	n int
}

func (r ma1790Reader) Read(p []byte) (int, error) { return r.r.Read(p[:min(r.n, len(p))]) }

func TestMA1790RealChunkedPut(t *testing.T) {
	defer func() { ma1786Arm = 0 }()
	cases := []struct {
		name       string
		size, frag int
	}{
		{"short", (256 << 10) - 1, 4096},
		{"at-threshold", 256 << 10, 4096},
		{"above-threshold", (256 << 10) + 1, 1701},
		{"large-and-tail", (64 << 20) + (123 << 10), 32 << 10},
	}
	for _, c := range cases {
		p := make([]byte, c.size)
		rng := rand.NewChaCha8([32]byte{byte(c.size), byte(c.size >> 8), byte(c.size >> 16), 51})
		_, e := rng.Read(p)
		mustOK(t, e)
		for _, arm := range []int{0, 2, 3} {
			ma1786Arm = arm
			t.Run(fmt.Sprintf("%s/arm-%d", c.name, arm), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				defer func() {
					if s != nil {
						mustOK(t, s.Close())
					}
				}()
				mustOK(t, s.CreateBucket("b"))
				h, sig := newTestServerAndSignerFor(t, s)
				var seen bool
				// This channel records actual server-side transfer framing, not just
				// values assigned to the client-side Request.
				chunked := make(chan bool, 1)
				wire := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					chunked <- (r.ContentLength < 0 && len(r.TransferEncoding) == 1 && r.TransferEncoding[0] == "chunked")
					h.ServeHTTP(w, r)
				}))
				defer wire.Close()
				const path = "/b/normal"
				q, e := http.NewRequest(http.MethodPut, wire.URL+path, io.NopCloser(ma1790Reader{bytes.NewReader(p), c.frag}))
				mustOK(t, e)
				q.ContentLength = -1
				signTestRequest(t, q, sig, path, "", p, time.Now(), nil)
				start := time.Now()
				out, e := wire.Client().Do(q)
				mustOK(t, e)
				got, e := io.ReadAll(out.Body)
				mustOK(t, e)
				mustOK(t, out.Body.Close())
				seen = <-chunked
				if !seen || out.StatusCode != 200 || out.Header.Get("ETag") != fmt.Sprintf("\"%x\"", md5.Sum(p)) {
					t.Fatal("ordinary chunked transfer failed", seen, out.StatusCode, string(got))
				}
				ns := time.Since(start).Nanoseconds()
				packs := len(s.packSnap().packs)
				wire.Close()
				mustOK(t, s.Close())
				s, e = OpenStore(root)
				mustOK(t, e)
				h, sig = newTestServerAndSignerFor(t, s)
				var ranges int
				for _, start := range []int{0, c.size / 2, c.size - 4096} {
					q := httptest.NewRequest(http.MethodGet, path, nil)
					q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, start+4095))
					signTestRequest(t, q, sig, path, "", nil, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), p[start:start+4096]) {
						t.Fatal("exact signed range differs", w.Code, start)
					}
					ranges++
				}
				t.Logf("MA1790 row lane=%s arm=%d bytes=%d total_ns=%d packs=%d exact=%d", c.name, arm, len(p), ns, packs, ranges)
			})
		}
	}
}
