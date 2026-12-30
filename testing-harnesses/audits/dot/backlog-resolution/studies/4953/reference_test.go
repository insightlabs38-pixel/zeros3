package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"
)

type replay4951Slow struct {
	rec     *httptest.ResponseRecorder
	first   chan struct{}
	release chan struct{}
	once    sync.Once
}

func (w *replay4951Slow) Header() http.Header  { return w.rec.Header() }
func (w *replay4951Slow) WriteHeader(code int) { w.rec.WriteHeader(code) }
func (w *replay4951Slow) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.first); <-w.release })
	return w.rec.Write(p)
}
func TestMA13PairedReplayAdmission4953(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := filepath.Join(os.Getenv("ZS_GO_ROOT"), "src/cmd/compile/internal/ssa")
	paths, e := filepath.Glob(filepath.Join(root, "*.go"))
	must(e)
	var raw []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		raw = append(raw, b...)
		if len(raw) >= 2<<20 {
			break
		}
	}
	if len(raw) < 2<<20 {
		t.Fatal("source too small")
	}
	raw = raw[:2<<20]
	t.Logf("actual source SHA=%x", sha256.Sum256(raw))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("replay4951"))
	must(s.ensureFeature(agFeature))
	plannedTotal, rawTotal := 0, 0
	type item struct {
		key      string
		body     []byte
		capacity int
	}
	var items []item
	sizes := []int{8192, 12288, 16384, 8192, 24576, 16384, 12288, 8192, 24576, 16384, 12288, 8192, 32768, 49152, 65536, 98304, 131072, 196608}
	for i, n := range sizes {
		off := (i * 73729) % (len(raw) - n)
		var b bytes.Buffer
		gz, e := gzip.NewWriterLevel(&b, 6)
		must(e)
		gz.Name = fmt.Sprintf("actual-%d", i)
		for j := 0; j < n; j += 16384 {
			_, e = gz.Write(raw[off+j : off+min(n, j+16384)])
			must(e)
			if j+16384 < n {
				must(gz.Flush())
			}
		}
		must(gz.Close())
		body := bytes.Clone(b.Bytes())
		key := fmt.Sprintf("s%02d", i)
		_, e = s.PutObject("replay4951", key, body, "application/gzip", nil)
		must(e)
		_, sm, e := s.headServed("replay4951", key)
		must(e)
		sum := sha256.Sum256(body)
		baseBody := body
		mode := "exact"
		if i%2 != 0 {
			var base bytes.Buffer
			gz, e := gzip.NewWriterLevel(&base, 1)
			must(e)
			gz.Name = fmt.Sprintf("basis-%d", i)
			_, e = gz.Write(raw[off : off+n])
			must(e)
			must(gz.Close())
			baseBody = base.Bytes()
			mode = "distance-corrected"
		}
		baseSum := sha256.Sum256(baseBody)
		bm := manifestV1{ObjectSHA256: hex.EncodeToString(baseSum[:]), TotalLength: int64(len(baseBody))}
		for off := 0; off < len(baseBody); off += 16384 {
			part := baseBody[off:min(off+16384, len(baseBody))]
			h := sha256.Sum256(part)
			bm.Chunks = append(bm.Chunks, chunkRef{SHA256: hex.EncodeToString(h[:]), Length: int64(len(part))})
		}
		c, e := prepareCompiledAuthority(ctx, bm, sm.man, baseBody, body, mode)
		if e != nil {
			t.Fatal("actual forced deflate profile", key, len(body), e)
		}
		rep, e := unmarshalRep(c.records[c.root.Rep], repProdLimits)
		must(e)
		idx, e := parseDeflateTranslate(rep.Recipe)
		must(e)
		for _, f := range idx.index.Frames {
			if f.Raw {
				rawTotal++
			} else {
				plannedTotal++
			}
		}
		must(s.stageCompiledAuthority(ctx, c, 0))
		r := &authRecord{SHA: sum, Size: int64(len(body)), Gen: 1, Form: authFormRep, Root: c.root}
		_, _, e = s.authProve(r, 3)
		must(e)
		must(s.authPublish(r))
		_, sm, e = s.headServed("replay4951", key)
		must(e)
		_, plan := planVerifiedDeflateReplay(s, "replay4951", key, sm)
		if plan == nil {
			t.Fatal("not eligible", key)
		}
		got, e := plan(ctx)
		if e != nil || !bytes.Equal(got, body) {
			t.Fatal(key, e)
		}
		items = append(items, item{key, body, cap(got)})
	}
	_, e = s.finishAuthorityArchive(ctx, 0)
	must(e)
	t.Logf("actual mixed compiler native frames planned=%d raw=%d", plannedTotal, rawTotal)
	for _, x := range items {
		_, sm, e := s.headServed("replay4951", x.key)
		must(e)
		_, plan := planVerifiedDeflateReplay(s, "replay4951", x.key, sm)
		if plan == nil {
			t.Fatal("post-archive eligibility", x.key)
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep)
	}
	maxcap := 0
	for _, x := range items {
		maxcap = max(maxcap, x.capacity)
	}
	budget := maxcap + items[0].capacity + items[1].capacity
	creds := Credentials{AccessKeyID: "local-replay-test", SecretAccessKey: "local-test-only"}
	runArm := func(rep int, stock bool) {
		replay4953UseStock = stock
		replay4953Calls.Store(0)
		replay4953NS.Store(0)
		var beforeMem, afterMem runtime.MemStats
		runtime.ReadMemStats(&beforeMem)
		startArm := time.Now()
		srv := NewServer(s, creds, "us-east-1")
		must(srv.enableVerifiedReplayTier(budget))
		t.Logf("actual eligible bodies=%d budget=%d capacities=%v", len(items), budget, func() []int {
			var q []int
			for _, x := range items {
				q = append(q, x.capacity)
			}
			return q
		}())
		req := func(i int, partial bool) *http.Request {
			r := httptest.NewRequest("GET", "http://localhost/replay4951/"+items[i].key, nil)
			if partial {
				r.Header.Set("Range", "bytes=0-127")
			}
			empty := sha256.Sum256(nil)
			must(signSigV4Request(r, creds, "us-east-1", hex.EncodeToString(empty[:]), time.Now()))
			return r
		}
		var multi, single, zero, refused, requests int
		var ns []time.Duration
		get := func(i int, partial bool) {
			before, _ := srv.verifiedReplay.counts()
			w := httptest.NewRecorder()
			start := time.Now()
			srv.ServeHTTP(w, req(i, partial))
			ns = append(ns, time.Since(start))
			want := items[i].body
			code := 200
			if partial {
				want = want[:128]
				code = 206
			}
			if w.Code != code || !bytes.Equal(w.Body.Bytes(), want) {
				t.Fatal("signed body", i, partial, w.Code, w.Body.Len(), len(want))
			}
			after, _ := srv.verifiedReplay.counts()
			d := after.Evicted - before.Evicted
			if d == 0 {
				zero++
			} else if d == 1 {
				single++
			} else {
				multi++
			}
			refused += int(after.Refused - before.Refused)
			requests++
		}
		// Warm the smaller bodies then pin one actual cache hit with a slow signed
		// reader while larger verified producers create multiple-victim pressure.
		for i := 0; i < 12; i++ {
			get(i, false)
		}
		get(11, false)
		w := &replay4951Slow{rec: httptest.NewRecorder(), first: make(chan struct{}), release: make(chan struct{})}
		done := make(chan struct{})
		r := req(11, false)
		go func() { srv.ServeHTTP(w, r); close(done) }()
		var releaseOnce sync.Once
		release := func() { releaseOnce.Do(func() { close(w.release) }) }
		defer func() {
			release()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
			}
		}()
		select {
		case <-w.first:
		case <-time.After(10 * time.Second):
			release()
			t.Fatal("slow signed reader did not start")
		}
		pinned := 0
		srv.verifiedReplay.mu.Lock()
		for _, b := range srv.verifiedReplay.cache {
			if b.refs > 0 {
				pinned++
			}
		}
		srv.verifiedReplay.mu.Unlock()
		if pinned == 0 {
			release()
			<-done
			t.Fatal("slow reader not pinned")
		}
		for _, i := range []int{17, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 16, 12, 13, 14, 15, 17, 11} {
			get(i, false)
			get(i, true)
		}
		release()
		<-done
		if w.rec.Code != 200 || !bytes.Equal(w.rec.Body.Bytes(), items[11].body) {
			t.Fatal("pinned signed body")
		}
		a, b := srv.verifiedReplay.counts()
		if multi == 0 || a.Hits+a.RangeHits == 0 || a.Misses == 0 || a.Resident > budget {
			t.Fatal("actual pressure not exercised", multi, a, b)
		}
		t.Logf("signed requests=%d pinned=%d zero=%d single=%d multi=%d refused=%d stats=%+v flights=%+v", requests, pinned, zero, single, multi, refused, a, b)
		sort.Slice(ns, func(i, j int) bool { return ns[i] < ns[j] })
		runtime.ReadMemStats(&afterMem)
		t.Logf("pair=%d stock=%t admission calls=%d ns=%d total alloc bytes=%d elapsed=%v median=%v p95=%v", rep, stock, replay4953Calls.Load(), replay4953NS.Load(), afterMem.TotalAlloc-beforeMem.TotalAlloc, time.Since(startArm), ns[len(ns)/2], ns[(len(ns)-1)*95/100])
	}
	for rep := 0; rep < 3; rep++ {
		if rep%2 == 0 {
			runArm(rep, true)
			runArm(rep, false)
		} else {
			runArm(rep, false)
			runArm(rep, true)
		}
	}
}
