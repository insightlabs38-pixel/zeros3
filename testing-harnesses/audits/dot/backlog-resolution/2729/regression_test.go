package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type pacedWriter2718 struct {
	http.ResponseWriter
	tokens <-chan struct{}
}

func (w pacedWriter2718) Write(p []byte) (int, error) {
	n := 0
	for len(p) > 0 {
		<-w.tokens
		k, e := w.ResponseWriter.Write(p[:min(len(p), 16<<10)])
		n += k
		p = p[k:]
		if f, ok := w.ResponseWriter.(http.Flusher); ok {
			f.Flush()
		}
		if e != nil {
			return n, e
		}
		if k == 0 {
			return n, fmt.Errorf("no write progress")
		}
	}
	return n, nil
}

type observed2729 struct {
	mu      sync.Mutex
	active  int
	from    time.Time
	bytes   int64
	rate    float64
	samples int
}

func (m *observed2729) begin() { m.mu.Lock(); m.active++; m.mu.Unlock() }
func (m *observed2729) end() {
	m.mu.Lock()
	m.active--
	if m.active == 0 {
		m.from = time.Time{}
		m.bytes = 0
	}
	m.mu.Unlock()
}
func (m *observed2729) progress(n int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if m.from.IsZero() {
		m.from = now
		return
	}
	m.bytes += n
	if elapsed := now.Sub(m.from); elapsed >= 250*time.Millisecond && m.bytes >= 64<<10 {
		raw := float64(m.bytes) / elapsed.Seconds()
		if m.samples == 0 {
			m.rate = raw
		} else {
			m.rate = (m.rate + raw) / 2
		}
		m.samples++
		m.from = now
		m.bytes = 0
	}
}
func (m *observed2729) price() (float64, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rate, m.samples
}
func TestBacklogRemoteWindowRate2729(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	body = body[:8<<20]
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "owned/source", body, "", nil)
	must(e)
	cred := Credentials{AccessKeyID: "LOCAL2718", SecretAccessKey: "OwnedRateFixture2718"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	tokens := make(chan struct{})
	quit := make(chan struct{})
	defer close(quit)
	var gap atomic.Int64
	gap.Store(int64(2 * time.Millisecond))
	go func() {
		for {
			select {
			case <-quit:
				return
			case <-time.After(time.Duration(gap.Load())):
			}
			select {
			case <-quit:
				return
			case tokens <- struct{}{}:
			}
		}
	}()
	native := NewServer(s, cred, "us-east-1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { native.ServeHTTP(pacedWriter2718{w, tokens}, r) }))
	defer srv.Close()
	r := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "fixture", Region: "us-east-1", StoreID: "owned"})
	defer r.close()
	var delivered atomic.Int64
	var meter observed2729
	fetch := func(off, n int) error {
		meter.begin()
		defer meter.end()
		v := make([]byte, n)
		var dst [][]byte
		for i := 0; i < n; i += 16 << 10 {
			dst = append(dst, v[i:min(i+16<<10, n)])
		}
		e := r.getInto(t.Context(), "source", int64(len(body)), int64(off), dst, func(i int) { delivered.Add(int64(len(dst[i]))); meter.progress(int64(len(dst[i]))) })
		if e == nil && !bytes.Equal(v, body[off:off+n]) {
			return fmt.Errorf("exact source range")
		}
		return e
	}
	must(fetch(0, 512<<10))
	r.link.mu.Lock()
	baseBW := r.link.bw
	r.link.mu.Unlock()
	t.Logf("actual native initialized bw=%.0f B/s", baseBW)
	gap.Store(int64(6 * time.Millisecond))
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 2; j++ {
				if e := fetch((i+j)*512<<10, 2<<20); e != nil {
					errs <- e
					return
				}
			}
		}(i)
	}
	end := make(chan struct{})
	go func() { wg.Wait(); close(end) }()
	at := time.Now()
	last := at
	prev := delivered.Load()
	ticks := 0
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case now := <-ticker.C:
			n := delivered.Load()
			r.link.mu.Lock()
			bw, flow, busy := r.link.bw, r.link.flow, r.link.inflight
			r.link.mu.Unlock()
			rate, samples := meter.price()
			t.Logf("actual elapsed=%s native busy=%d expected token gap=%s observed useful B/s=%.0f native busy bw=%.0f per-flow=%.0f reference aggregate=%.0f samples=%d", now.Sub(at).Round(time.Millisecond), busy, time.Duration(gap.Load()), float64(n-prev)/now.Sub(last).Seconds(), bw, flow, rate, samples)
			prev, last = n, now
			ticks++
			if ticks == 8 {
				gap.Store(int64(time.Millisecond))
			}
		case <-end:
			close(errs)
			for e := range errs {
				must(e)
			}
			if ticks < 9 {
				t.Fatal("continuous workload too short", ticks)
			}
			r.link.mu.Lock()
			finalBW := r.link.bw
			r.link.mu.Unlock()
			t.Logf("actual signed ranges complete bytes=%d final native aggregate bw=%.0f", delivered.Load(), finalBW)
			rate, samples := meter.price()
			if samples < 3 {
				t.Fatal("actual aggregate windows", samples)
			}
			for i := 0; i < 4; i++ {
				must(fetch(i*16384, 16384))
				time.Sleep(300 * time.Millisecond)
			}
			next, count := meter.price()
			if next != rate || count != samples {
				t.Fatal("idle or short burst changed reference", rate, next, samples, count)
			}
			t.Logf("actual idle separated signed short bursts retain rate=%.0f samples=%d", next, count)
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			return
		}
	}
}
