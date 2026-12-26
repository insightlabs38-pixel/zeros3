package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

type slowRangeWriter1843 struct {
	http.ResponseWriter
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (w *slowRangeWriter1843) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.entered); <-w.release })
	return w.ResponseWriter.Write(p)
}
func TestBacklogNativeTransientRange1843(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("range"))
	corpus := os.Getenv("ZS_DOT_CORPUS1820")
	if corpus == "" {
		corpus = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	}
	body, e := os.ReadFile(filepath.Join(corpus, "curl-8.24.0.tar.gz"))
	ok(e)
	o, e := s.PutObject("range", "archive", body, "application/gzip", nil)
	ok(e)
	man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
	ok(e)
	sum, e := decodeHexSHA256(man.ObjectSHA256)
	ok(e)
	root, _, e := s.repConstructAt(man, nil, nil, 0, true)
	ok(e)
	rec := &authRecord{SHA: sum, Size: man.TotalLength, Gen: 1, Form: authFormRep, Root: root}
	proof := s.newAuthProofSet()
	_, _, e = proof.prove(t.Context(), rec, nil, 2, nil)
	ok(e)
	proof.close()
	ok(s.authPublish(rec))
	_, sm, e := s.headServed("range", "archive")
	ok(e)
	cred := Credentials{AccessKeyID: "LOCAL1843", SecretAccessKey: "NativeRangeLocalOnly"}
	server := NewServer(s, cred, "us-east-1")
	enter, release := make(chan struct{}), make(chan struct{})
	var released sync.Once
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-ZS-Dot-Slow") == "1" {
			server.ServeHTTP(&slowRangeWriter1843{ResponseWriter: w, entered: enter, release: release}, r)
			return
		}
		server.ServeHTTP(w, r)
	}))
	defer hs.Close()
	defer released.Do(func() { close(release) })
	cfg := syncClientConfig{Endpoint: hs.URL, Region: "us-east-1", Creds: cred}
	offset := int64(1<<20) + 123
	rangeFor := func(shape string, i int) byteRange {
		off := offset
		switch shape {
		case "overlap":
			off += int64(i%8) * 512
		case "distinct":
			off += int64(i) * 32768
		}
		return byteRange{off, off + 4095}
	}
	signed := func(r byteRange, slow bool) error {
		h := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", r.start, r.end)}
		if slow {
			h["X-ZS-Dot-Slow"] = "1"
		}
		resp, p, e := cfg.signAndDo(t.Context(), http.MethodGet, "/range/archive", nil, h)
		if e != nil {
			return e
		}
		if resp.StatusCode != 206 || !bytes.Equal(p, body[r.start:r.end+1]) {
			return fmt.Errorf("range response status=%d bytes=%d", resp.StatusCode, len(p))
		}
		return nil
	}
	consume := func(r byteRange) ([]byte, error) {
		rd := s.openServedReader(sm, r)
		defer rd.close()
		var b []byte
		for {
			p, e := rd.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				return nil, e
			}
			b = append(b, p...)
		}
		if !bytes.Equal(b, body[r.start:r.end+1]) {
			return nil, fmt.Errorf("wrong native bytes")
		}
		return b, nil
	}
	type flight struct {
		done chan struct{}
		p    []byte
		e    error
	}
	for _, shape := range []string{"same", "overlap", "distinct"} {
		for _, n := range []int{8, 32} {
			for trial := range 3 {
				for _, mode := range []string{"signed", "direct", "flight"} {
					s.SetWindowCache(8 << 20)
					var mu sync.Mutex
					flights := map[byteRange]*flight{}
					joins := 0
					shared := func(r byteRange) error {
						mu.Lock()
						f := flights[r]
						if f != nil {
							joins++
							mu.Unlock()
							<-f.done
							if f.e != nil {
								return f.e
							}
							if !bytes.Equal(f.p, body[r.start:r.end+1]) {
								return fmt.Errorf("joined bytes")
							}
							return nil
						}
						f = &flight{done: make(chan struct{})}
						flights[r] = f
						mu.Unlock()
						f.p, f.e = consume(r)
						mu.Lock()
						delete(flights, r)
						close(f.done)
						mu.Unlock()
						return f.e
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					reads := s.auth.rangeReads.Load()
					gate := make(chan struct{})
					errs := make(chan error, n)
					var wg sync.WaitGroup
					for i := range n {
						wg.Add(1)
						go func(i int) {
							defer wg.Done()
							<-gate
							r := rangeFor(shape, i)
							switch mode {
							case "signed":
								errs <- signed(r, false)
							case "direct":
								_, e := consume(r)
								errs <- e
							case "flight":
								errs <- shared(r)
							}
						}(i)
					}
					st := time.Now()
					close(gate)
					wg.Wait()
					elapsed := time.Since(st)
					close(errs)
					for e := range errs {
						ok(e)
					}
					runtime.ReadMemStats(&b)
					stats := s.WindowCacheStats()
					t.Logf("shape=%s n=%d trial=%d mode=%s wall_ns=%d alloc=%d auth_opens=%d reference_joins=%d span_hit=%d span_miss=%d span_kept=%d native_joins=%d retained=%d decoded=%d", shape, n, trial, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, s.auth.rangeReads.Load()-reads, joins, stats.SpanHits, stats.SpanMisses, stats.SpanKept, stats.Joins, stats.Bytes, stats.DecodedBytes)
				}
			}
		}
	}
	// Actual signed HTTP response with first writer stalled. Ensure second
	// independent reader can finish before the first output writer is released.
	s.SetWindowCache(8 << 20)
	done := make(chan error, 1)
	go func() { done <- signed(rangeFor("same", 0), true) }()
	select {
	case <-enter:
	case <-time.After(10 * time.Second):
		t.Fatal("slow writer not reached")
	}
	fast := make(chan error, 1)
	go func() { fast <- signed(rangeFor("same", 0), false) }()
	select {
	case e := <-fast:
		ok(e)
	case <-time.After(10 * time.Second):
		t.Fatal("fast reader waited on slow writer")
	}
	released.Do(func() { close(release) })
	ok(<-done)
	t.Log("actual signed identical fast reader finished while first response writer stalled")
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
