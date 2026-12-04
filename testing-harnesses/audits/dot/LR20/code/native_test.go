package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

type lr20Check struct {
	want []byte
	at   int
	bad  bool
}

func (w *lr20Check) Write(p []byte) (int, error) {
	end := w.at + len(p)
	if end > len(w.want) || !bytes.Equal(p, w.want[w.at:end]) {
		w.bad = true
		return 0, errors.New("nonexact test response")
	}
	w.at = end
	return len(p), nil
}

type lr20Sink struct {
	h         http.Header
	status    int
	check     lr20Check
	failAfter int
}

func (w *lr20Sink) Header() http.Header {
	if w.h == nil {
		w.h = make(http.Header)
	}
	return w.h
}
func (w *lr20Sink) WriteHeader(status int) { w.status = status }
func (w *lr20Sink) Write(p []byte) (int, error) {
	if w.failAfter > 0 && w.check.at >= w.failAfter {
		return 0, errors.New("ordinary destination closed")
	}
	return w.check.Write(p)
}

type lr20Case struct {
	c        ma30Case
	name     string
	start, n int
}

var lr20Cases = []lr20Case{
	{ma30Cases[1], "SQLite4K", 544768, 4096},
	{ma30Cases[3], "CARIndex4K", 3192401, 4096},
	{ma30Cases[3], "CARWhole", 0, 0},
	{ma30Cases[4], "Tar1B", 60512, 1},
	{ma30Cases[4], "Tar4K", 60512, 4096},
	{ma30Cases[4], "Tar64K", 60512, 65536},
	{ma30Cases[4], "TarTailAfterPiece", 10000, 262145},
	{ma30Cases[4], "TarCDCControl", 0, 0},
	{ma30Cases[4], "TarWhole", 0, 0},
}

func lr20Server(tb testing.TB, c lr20Case) (*Store, *Server, testSigner, []byte) {
	tb.Helper()
	dir := os.Getenv("MA30_FIXTURES")
	if c.c.name == "TAR" {
		dir = os.Getenv("MA30_TAR")
	}
	if dir == "" {
		tb.Skip("require fixed LR19/MA30 native fixtures")
	}
	s, e := OpenStore(dir)
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	s.setRepMode(repModePrefer)
	data, e := ma30Payload(c.c)
	if e != nil {
		tb.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "LR20_LOOPBACK_FIXTURE", SecretAccessKey: "only-for-lr20-local-native-read-controls"}
	server := NewServer(s, creds, "us-east-1")
	// Default structured GET intentionally uses CDC for whole objects.
	// Force the real representation only via the repository research hook,
	// which is invoked after the normal signed HTTP request has authenticated.
	if c.name == "CARWhole" || c.name == "TarWhole" {
		server.researchReplay = func(_ context.Context, _, _ string, m *servedManifest) (objectReader, error) {
			man := m.manifest()
			return s.repOpenReader(man, byteRange{start: 0, end: man.TotalLength - 1})
		}
	}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	return s, server, signer, data
}

func lr20Request(tb testing.TB, c lr20Case, addr string, signer testSigner, p []byte) (*http.Request, []byte, int) {
	tb.Helper()
	req, e := http.NewRequest(http.MethodGet, addr+"/b/"+c.c.key, nil)
	if e != nil {
		tb.Fatal(e)
	}
	want := p
	status := http.StatusOK
	var opts *signOpts
	if c.n > 0 {
		end := c.start + c.n
		if end > len(p) {
			tb.Fatal("inexact fixture range", c.name, end, len(p))
		}
		want = p[c.start:end]
		status = http.StatusPartialContent
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", c.start, end-1))
		opts = &signOpts{extraSignedHeaders: []string{"range"}}
	}
	lr20SignTestRequest(tb, req, signer, req.URL.Path, req.URL.RawQuery, nil, time.Now(), opts)
	return req, want, status
}

func TestLR20NativeSigned(t *testing.T) {
	for _, c := range lr20Cases {
		t.Run(c.name, func(t *testing.T) {
			s, server, signer, p := lr20Server(t, c)
			ts := httptest.NewServer(server)
			defer ts.Close()
			before := s.rep.reads.Load() + s.rep.rangeReads.Load()
			req, want, status := lr20Request(t, c, ts.URL, signer, p)
			response, e := ts.Client().Do(req)
			if e != nil {
				t.Fatal(e)
			}
			w := lr20Check{want: want}
			n, e := io.CopyBuffer(&w, response.Body, make([]byte, 32768))
			response.Body.Close()
			if e != nil || n != int64(len(want)) || response.StatusCode != status || w.bad || response.ContentLength != int64(len(want)) {
				t.Fatal(c.name, response.Status, n, e)
			}
			wantedDelta := uint64(1)
			if c.name == "TarCDCControl" {
				wantedDelta = 0
			}
			if uint64(s.rep.reads.Load()+s.rep.rangeReads.Load()-before) != wantedDelta {
				t.Fatal("expected representation, got fallback", c.name)
			}
			t.Logf("LR20SIGNED %s %d %d %x %s", c.name, status, n, sha256.Sum256(want), response.Header.Get("Content-Range"))
		})
	}
}

func TestLR20NativeEarlyClose(t *testing.T) {
	c := lr20Cases[len(lr20Cases)-1]
	_, server, signer, p := lr20Server(t, c)
	for _, f := range []int{1, repStreamPiece + 1} {
		req, want, status := lr20Request(t, c, "http://127.0.0.1", signer, p)
		req.RequestURI = req.URL.RequestURI()
		sink := &lr20Sink{check: lr20Check{want: want}, failAfter: f}
		done := make(chan struct{})
		go func() { server.ServeHTTP(sink, req); close(done) }()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("handler blocked after destination stop")
		}
		if sink.check.bad || sink.status != status || sink.check.at < f || sink.check.at >= len(want) {
			t.Fatal("not a bounded early close", f, sink.check.at, sink.status)
		}
	}
}

func BenchmarkLR20Native(b *testing.B) {
	for _, c := range lr20Cases {
		b.Run(c.name, func(b *testing.B) {
			_, server, signer, p := lr20Server(b, c)
			for _, path := range []string{"Handler", "Loopback"} {
				b.Run(path, func(b *testing.B) {
					addr := "http://127.0.0.1"
					var client *http.Client
					if path == "Loopback" {
						ts := httptest.NewServer(server)
						b.Cleanup(ts.Close)
						addr = ts.URL
						client = ts.Client()
					}
					req, want, status := lr20Request(b, c, addr, signer, p)
					b.ReportAllocs()
					b.SetBytes(int64(len(want)))
					b.ResetTimer()
					b.RunParallel(func(pb *testing.PB) {
						var sink lr20Sink
						var check lr20Check
						scratch := make([]byte, 32<<10)
						for pb.Next() {
							msg := req.Clone(req.Context())
							if client == nil {
								msg.RequestURI = msg.URL.RequestURI()
								sink = lr20Sink{check: lr20Check{want: want}}
								server.ServeHTTP(&sink, msg)
								if sink.status != status || sink.check.at != len(want) || sink.check.bad {
									b.Error("handler mismatch")
									return
								}
							} else {
								resp, e := client.Do(msg)
								if e != nil {
									b.Error(e)
									return
								}
								check = lr20Check{want: want}
								n, e := io.CopyBuffer(&check, resp.Body, scratch)
								resp.Body.Close()
								if e != nil || n != int64(len(want)) || resp.StatusCode != status || check.bad {
									b.Error("socket mismatch", e)
									return
								}
							}
						}
					})
				})
			}
		})
	}
}
