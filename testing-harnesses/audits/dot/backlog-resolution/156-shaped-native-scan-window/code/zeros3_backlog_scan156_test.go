package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Owned loopback shared-link simulator adapted from DF22's shared token bucket.
// Larger response blocks avoid 32KiB sub-millisecond sleeps dominating the
// high-bandwidth setting. Actual achieved rates are reported, not WAN claims.
type scan156Bucket struct {
	mu   sync.Mutex
	next time.Time
}

func (b *scan156Bucket) wait(n int, rate int64) {
	if n <= 0 || rate <= 0 {
		return
	}
	b.mu.Lock()
	now := time.Now()
	if b.next.Before(now) {
		b.next = now
	}
	b.next = b.next.Add(time.Duration(float64(n) / float64(rate) * float64(time.Second)))
	until := b.next
	b.mu.Unlock()
	time.Sleep(time.Until(until))
}

type scan156Proxy struct {
	url           string
	client        *http.Client
	rate, delay   atomic.Int64
	down          scan156Bucket
	gets, payload atomic.Int64
}

func (x *scan156Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, e := io.ReadAll(r.Body)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	time.Sleep(time.Duration(x.delay.Load()))
	if r.Method == http.MethodGet {
		x.gets.Add(1)
	}
	q, e := http.NewRequestWithContext(r.Context(), r.Method, x.url+r.URL.RequestURI(), bytes.NewReader(body))
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	q.Header = r.Header.Clone()
	q.Host = r.Host
	resp, e := x.client.Do(q)
	if e != nil {
		http.Error(w, e.Error(), 502)
		return
	}
	defer resp.Body.Close()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	buf := make([]byte, 256<<10)
	for {
		n, e := io.ReadFull(resp.Body, buf)
		if n > 0 {
			x.down.wait(n, x.rate.Load())
			x.payload.Add(int64(n))
			if _, z := w.Write(buf[:n]); z != nil {
				return
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		if e != nil {
			return
		}
	}
}
func TestBacklogScan156(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var rows [][]byte
	seen := map[[32]byte]bool{}
	for _, file := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"} {
		p, e := os.ReadFile(filepath.Join(root, file))
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+(64<<10) <= len(p) && len(rows) < 512; off += 64 << 10 {
			v := p[off : off+(64<<10)]
			h := sha256.Sum256(v)
			if !seen[h] {
				seen[h] = true
				rows = append(rows, v)
			}
		}
	}
	if len(rows) < 512 {
		t.Fatal("real rows")
	}
	backend, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer backend.Close()
	if e = backend.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "LOCALSCAN156TEST", SecretAccessKey: "OwnedLoopbackFixture156NoExternalCredential"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	origin := httptest.NewServer(NewServer(backend, creds, "us-east-1"))
	defer origin.Close()
	proxy := &scan156Proxy{url: origin.URL, client: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64}}}
	srv := httptest.NewServer(proxy)
	defer srv.Close()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.Close()
	if e = RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "scan156", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rs, e := remoteStoreFor(dir)
	if e != nil {
		t.Fatal(e)
	}
	var group []offloadMember
	var sums [][32]byte
	for j := 0; j < 2; j++ {
		b, e := s.newPackBuilder(tierCold, nil, 256)
		if e != nil {
			t.Fatal(e)
		}
		for _, q := range rows[j*256 : (j+1)*256] {
			b.Add(sha256.Sum256(q), q)
		}
		p, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierCold, p, entries)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(info.path)
		if e != nil {
			t.Fatal(e)
		}
		sums = append(sums, sha256.Sum256(raw))
		group = append(group, offloadMember{info: info})
	}
	total, verify, _, e := s.offloadObject(t.Context(), rs, group, false)
	if e != nil || total != verify {
		t.Fatal("native offload", e)
	}
	old := remoteScanWindow
	defer func() { remoteScanWindow = old }()
	for _, mbit := range []int64{100, 1000} {
		for _, scans := range []int{1, 2} {
			for rep := 0; rep < 3; rep++ {
				sizes := []int64{4 << 20, 8 << 20, 16 << 20}
				for k := range sizes {
					win := sizes[(k+rep)%len(sizes)]
					if remoteScanHeld.Load() != 0 {
						t.Fatal("prior scan window still held")
					}
					remoteScanWindow = win
					closeRemoteStore(dir)
					rs, e = remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					proxy.rate.Store(mbit * 1000000 / 8)
					proxy.delay.Store(int64(80 * time.Millisecond))
					before := rs.snapshot()
					g0, p0 := proxy.gets.Load(), proxy.payload.Load()
					start, cpu := time.Now(), heat93CPU()
					var wg sync.WaitGroup
					errs := make([]error, scans)
					var peak atomic.Int64
					stop, stopped := make(chan struct{}), make(chan struct{})
					go func() {
						defer close(stopped)
						ticker := time.NewTicker(time.Millisecond)
						defer ticker.Stop()
						for {
							select {
							case <-stop:
								return
							case <-ticker.C:
								n := remoteScanHeld.Load()
								for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
								}
							}
						}
					}()
					for i := 0; i < scans; i++ {
						wg.Add(1)
						go func(i int) {
							defer wg.Done()
							f, e := openPackScan(group[i].info.path)
							if e != nil {
								errs[i] = e
								return
							}
							h := sha256.New()
							n, e := io.Copy(h, struct{ io.Reader }{f})
							f.Close()
							if e != nil || n != group[i].info.size || !bytes.Equal(h.Sum(nil), sums[i][:]) {
								errs[i] = fmt.Errorf("scan exact %d: %w", n, e)
							}
						}(i)
					}
					wg.Wait()
					close(stop)
					<-stopped
					wall, used := time.Since(start), heat93CPU()-cpu
					for _, e := range errs {
						if e != nil {
							t.Fatal(e)
						}
					}
					if remoteScanHeld.Load() != 0 {
						t.Fatal("scan budget leaked")
					}
					d := remoteStatsDelta(rs.snapshot(), before)
					t.Logf("mbit=%d scans=%d rep=%d window=%d wall=%s CPU=%s GETs=%d GETbytes=%d proxyGETs=%d proxyBytes=%d peak_window_bytes=%d linkRTTms=%.2f linkMBps=%.2f", mbit, scans, rep, win, wall, used, d.Gets, d.GetBytes, proxy.gets.Load()-g0, proxy.payload.Load()-p0, peak.Load(), d.LinkRTTms, d.LinkMBps)
				}
			}
		}
	}
}
