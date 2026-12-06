package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

type ma130Transport struct {
	data     []byte
	cutoff   int
	cuts     atomic.Int64
	requests atomic.Int64
	gate     *ma130Gate
}
type ma130Gate struct {
	reached, goOn chan struct{}
	limit         int
}
type ma130GatedReader struct {
	io.Reader
	gate  *ma130Gate
	read  int
	awake bool
}

func (g *ma130GatedReader) Read(p []byte) (int, error) {
	if !g.awake && g.read >= g.gate.limit {
		g.awake = true
		close(g.gate.reached)
		<-g.gate.goOn
	}
	if !g.awake && len(p) > g.gate.limit-g.read {
		p = p[:g.gate.limit-g.read]
	}
	n, e := g.Reader.Read(p)
	g.read += n
	return n, e
}

func (m *ma130Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	var lo, hi int
	n, e := fmt.Sscanf(req.Header.Get("Range"), "bytes=%d-%d", &lo, &hi)
	if e != nil || n != 2 || lo < 0 || hi < lo || hi >= len(m.data) {
		return nil, fmt.Errorf("unexpected range: %q", req.Header.Get("Range"))
	}
	m.requests.Add(1)
	var rd io.Reader = bytes.NewReader(m.data[lo : hi+1])
	if m.cutoff > 0 && hi-lo+1 > m.cutoff && m.cuts.CompareAndSwap(0, 1) {
		rd = io.LimitReader(rd, int64(m.cutoff))
	}
	if m.gate != nil {
		rd = &ma130GatedReader{Reader: rd, gate: m.gate}
	}
	hdr := make(http.Header)
	hdr.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(m.data)))
	hdr.Set("Content-Length", strconv.Itoa(hi-lo+1))
	return &http.Response{StatusCode: 206, Status: "206 Partial Content", Header: hdr, ContentLength: int64(hi - lo + 1), Body: io.NopCloser(rd), Request: req}, nil
}
func ma130Fixture(n int) (*remoteStore, *ma130Transport) {
	m := &ma130Transport{data: make([]byte, n)}
	for i := range m.data {
		m.data[i] = byte((i*13 + i/41 + 21) % 251)
	}
	r := newRemoteStore(remoteConfig{Endpoint: "http://local.test", Bucket: "b", Region: "us-east-1"})
	r.creds = Credentials{AccessKeyID: "fixture", SecretAccessKey: "fixture-only-not-a-secret"}
	r.http = &http.Client{Transport: m}
	return r, m
}
func TestMA130Streaming(t *testing.T) {
	page := int(remotePageBytes)
	r, m := ma130Fixture(4 * page)
	m.gate = &ma130Gate{reached: make(chan struct{}), goOn: make(chan struct{}), limit: page}
	released := false
	defer func() {
		if !released {
			close(m.gate.goOn)
		}
	}()
	pages, owned := r.acquire("k", 0, 3)
	finished := make(chan struct{})
	go func() { r.fill("k", int64(len(m.data)), pages, owned, 0); close(finished) }()
	select {
	case <-m.gate.reached:
	case <-time.After(3 * time.Second):
		t.Fatal("transport did not stream")
	}
	select {
	case <-pages[0].ready:
	default:
		t.Fatal("first page did not publish before tail")
	}
	if pages[0].err != nil || !bytes.Equal(pages[0].data, m.data[:page]) {
		t.Fatal("first page mismatch")
	}
	select {
	case <-finished:
		t.Fatal("tail completed too early")
	default:
	}
	close(m.gate.goOn)
	released = true
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("tail did not finish")
	}
	for i, pg := range pages {
		if pg.err != nil || !bytes.Equal(pg.data, m.data[i*page:(i+1)*page]) {
			t.Fatal("tail page", i, pg.err)
		}
	}
}
func TestMA130CacheRetry(t *testing.T) {
	page := int(remotePageBytes)
	r, m := ma130Fixture(18*page + 731)
	m.cutoff = 17*page + 13
	out := make([]byte, len(m.data))
	if err := r.readAt("k", int64(len(m.data)), out, 0, true); err != nil || !bytes.Equal(out, m.data) {
		t.Fatal("retry output", err)
	}
	if m.cuts.Load() != 1 || m.requests.Load() != 2 || r.snapshot().Retries != 1 {
		t.Fatal("unexpected retry counts", m.cuts.Load(), m.requests.Load())
	}
	if err := r.readAt("k", int64(len(m.data)), out, 0, true); err != nil || !bytes.Equal(out, m.data) || m.requests.Load() != 2 {
		t.Fatal("warm read", err, m.requests.Load())
	}
}
func BenchmarkMA130Cache(b *testing.B) {
	adapt := remoteAdaptive
	remoteAdaptive = false
	b.Cleanup(func() { remoteAdaptive = adapt })
	for _, tc := range []struct {
		pages int
		mode  string
	}{{1, "cold"}, {8, "cold"}, {32, "cold"}, {128, "cold"}, {32, "warm"}, {32, "retry"}} {
		b.Run(fmt.Sprintf("%d/%s", tc.pages, tc.mode), func(b *testing.B) {
			size := int(remotePageBytes) * tc.pages
			r, m := ma130Fixture(size)
			if tc.mode == "retry" {
				m.cutoff = size - int(remotePageBytes) + 13
			}
			out := make([]byte, size)
			if tc.mode == "warm" {
				if e := r.readAt("k", int64(size), out, 0, true); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if tc.mode != "warm" {
					r.invalidate("k", 0, int64(size))
					m.cuts.Store(0)
				}
				if err := r.readAt("k", int64(size), out, 0, true); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			if !bytes.Equal(out, m.data) {
				b.Fatal("read bytes")
			}
		})
	}
}
