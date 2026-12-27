package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativeLargeMerge2273(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var lines [][]byte
	sourceRoot := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	stop := fmt.Errorf("enough")
	e := filepath.WalkDir(sourceRoot, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || filepath.Ext(p) != ".go" {
			return nil
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		defer f.Close()
		r := bufio.NewScanner(f)
		r.Buffer(make([]byte, 4096), 1<<20)
		for r.Scan() {
			lines = append(lines, bytes.Clone(r.Bytes()))
			if len(lines) >= 850000 {
				return stop
			}
		}
		return r.Err()
	})
	if e != nil && e != stop {
		t.Fatal(e)
	}
	if len(lines) < 800000 {
		t.Fatal("actual source population", len(lines))
	}

	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("state2246"))
	cred := Credentials{AccessKeyID: "LOCAL2246", SecretAccessKey: "NativeStateBoundedMerge"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	for _, kind := range []string{"latest"} {
		t.Run(kind, func(t *testing.T) {
			sp := &StreamStateSpec{Kind: kind, Key: "line", Order: "time", ID: "id"}
			if kind == "window" {
				sp.Width = 100
				sp.Order = ""
			}
			client := func() *streamStateClient {
				sc, e := newStreamClient(cfg, "s3://state2246/"+kind)
				must(e)
				c, e := newStreamStateClient(sc, "actual")
				must(e)
				return c
			}
			init := client()
			var runs []stateRun
			const count = 400000
			for gen := 0; gen < 3; gen++ {
				w := newStateRunWriter()
				base := gen * 200000
				for i := base; i < base+count; i++ {
					k := []byte(fmt.Sprintf("i%08d", i))
					must(w.add(k, binary.AppendUvarint(nil, uint64(i+gen*count))))
				}
				for i := base; i < base+count; i++ {
					line := lines[(i+gen*137)%len(lines)]
					if kind == "latest" {
						k := []byte(fmt.Sprintf("k%08d", i))
						l := stateLatest{off: int64(i + gen*count), time: int64(i + gen*17), del: i%31 == 0, val: line}
						must(w.add(k, l.encode()))
					} else {
						k := stateWindowKey(int64(i/100)*100, []byte(fmt.Sprintf("%08d", i)))
						v, ok := parseStateDec([]byte(fmt.Sprint(len(line))))
						if !ok {
							t.Fatal("decimal")
						}
						a := stateWindow{count: 1}
						a.addValue(&v)
						must(w.add(k, a.encode()))
					}
				}
				b, r := w.finish()
				r.Written = uint64(gen + 1)
				must(init.putRun(ctx, b, r))
				runs = append([]stateRun{r}, runs...)
			}
			// Same exact index/block/set bytes with a false whole-run identity
			// must not reach output publication. The scratch object is
			// intentionally named by an incorrect receipt for this control.
			bad := runs[0]
			_, source, e := init.whole(ctx, bad)
			must(e)
			bad.Sum = fmt.Sprintf("%x", sha256.Sum256([]byte("incorrect whole run identity")))
			_, e = init.put(ctx, init.runKey(bad), source, nil)
			must(e)
			control := client()
			if _, e = control.merge(ctx, sp, []stateRun{bad, runs[1], runs[2]}, 99); e == nil || control.stats.RunsWritten != 0 {
				t.Fatal("wrong whole source receipt published", e, control.stats)
			}

			source = nil
			init = nil
			runtime.GC()
			var original stateRun
			for rep := 0; rep < 1; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					t.Run(fmt.Sprintf("%d-%d", rep, arm), func(t *testing.T) {
						c := client()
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
						var r stateRun
						var e error
						if arm == 0 {
							r, e = c.mergeStock2273(ctx, sp, runs, 10)
						} else {
							r, e = c.merge(ctx, sp, runs, 10)
						}
						elapsed := time.Since(start)
						if arm == 1 && e == nil {
							if c.stats.Requests != 4 {
								t.Fatal("spooled merge changed request count", c.stats)
							}
						}
						close(stop)
						wg.Wait()
						runtime.ReadMemStats(&after)
						peak = max(peak, after.HeapAlloc)
						must(e)
						if original.Sum == "" {
							original = r
						} else if r != original {
							t.Fatal("exact serialized run identity", r, original)
						}
						_, body, e := c.whole(ctx, r)
						must(e)
						if fmt.Sprintf("%x", sha256.Sum256(body)) != original.Sum {
							t.Fatal("actual output bytes")
						}
						t.Logf("actual %s arm=%d rep=%d exact bytes=%d entries=%d requests=%d state_bytes=%d peak_extra=%d alloc=%d wall=%s", kind, arm, rep, r.Size, r.Entries, c.stats.Requests-1, c.stats.StateBytes-int64(len(body)), peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
					})
				}
			}
		})
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}

func TestBacklogNativeSmallMerge2273(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	if len(lines) < 200000 {
		t.Fatal("actual source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("state2241"))
	cred := Credentials{AccessKeyID: "LOCAL2241", SecretAccessKey: "NativeStateBoundedMerge"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	for _, kind := range []string{"latest", "window"} {
		t.Run(kind, func(t *testing.T) {
			sp := &StreamStateSpec{Kind: kind, Key: "line", Order: "time", ID: "id"}
			if kind == "window" {
				sp.Width = 100
				sp.Order = ""
			}
			client := func() *streamStateClient {
				sc, e := newStreamClient(cfg, "s3://state2241/"+kind)
				must(e)
				c, e := newStreamStateClient(sc, "actual")
				must(e)
				return c
			}
			init := client()
			var runs []stateRun
			const count = 60000
			for gen := 0; gen < 3; gen++ {
				w := newStateRunWriter()
				base := gen * 30000
				for i := base; i < base+count; i++ {
					k := []byte(fmt.Sprintf("i%08d", i))
					must(w.add(k, binary.AppendUvarint(nil, uint64(i+gen*count))))
				}
				for i := base; i < base+count; i++ {
					line := lines[(i+gen*137)%len(lines)]
					if kind == "latest" {
						k := []byte(fmt.Sprintf("k%08d", i))
						l := stateLatest{off: int64(i + gen*count), time: int64(i + gen*17), del: i%31 == 0, val: line}
						must(w.add(k, l.encode()))
					} else {
						k := stateWindowKey(int64(i/100)*100, []byte(fmt.Sprintf("%08d", i)))
						v, ok := parseStateDec([]byte(fmt.Sprint(len(line))))
						if !ok {
							t.Fatal("decimal")
						}
						a := stateWindow{count: 1}
						a.addValue(&v)
						must(w.add(k, a.encode()))
					}
				}
				b, r := w.finish()
				r.Written = uint64(gen + 1)
				must(init.putRun(ctx, b, r))
				runs = append([]stateRun{r}, runs...)
			}
			// Same exact index/block/set bytes with a false whole-run identity
			// must not reach output publication. The scratch object is
			// intentionally named by an incorrect receipt for this control.
			bad := runs[0]
			_, source, e := init.whole(ctx, bad)
			must(e)
			bad.Sum = fmt.Sprintf("%x", sha256.Sum256([]byte("incorrect whole run identity")))
			_, e = init.put(ctx, init.runKey(bad), source, nil)
			must(e)
			control := client()
			if _, e = control.merge(ctx, sp, []stateRun{bad, runs[1], runs[2]}, 99); e == nil || control.stats.RunsWritten != 0 {
				t.Fatal("wrong whole source receipt published", e, control.stats)
			}

			var original stateRun
			for rep := 0; rep < 2; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					t.Run(fmt.Sprintf("%d-%d", rep, arm), func(t *testing.T) {
						c := client()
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
						var r stateRun
						var e error
						if arm == 0 {
							r, e = c.mergeStock2273(ctx, sp, runs, 10)
						} else {
							r, e = c.merge(ctx, sp, runs, 10)
						}
						elapsed := time.Since(start)
						if arm == 1 && e == nil {
							if c.stats.Requests != 4 {
								t.Fatal("small dispatcher changed requests", c.stats)
							}
						}
						close(stop)
						wg.Wait()
						runtime.ReadMemStats(&after)
						peak = max(peak, after.HeapAlloc)
						must(e)
						if original.Sum == "" {
							original = r
						} else if r != original {
							t.Fatal("exact serialized run identity", r, original)
						}
						_, body, e := c.whole(ctx, r)
						must(e)
						if fmt.Sprintf("%x", sha256.Sum256(body)) != original.Sum {
							t.Fatal("actual output bytes")
						}
						t.Logf("actual %s arm=%d rep=%d exact bytes=%d entries=%d requests=%d state_bytes=%d peak_extra=%d alloc=%d wall=%s", kind, arm, rep, r.Size, r.Entries, c.stats.Requests-1, c.stats.StateBytes-int64(len(body)), peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
					})
				}
			}
		})
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}

func TestBacklogNativeSpoolWriter2273(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("spool2273"))
	cred := Credentials{AccessKeyID: "LOCAL2273", SecretAccessKey: "NativeStatePrivateSpool"}
	handler := NewServer(s, cred, "us-east-1")
	var refuse atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if refuse.Load() && r.Method == http.MethodPut {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	sc, e := newStreamClient(cfg, "s3://spool2273/test")
	must(e)
	c, e := newStreamStateClient(sc, "run")
	must(e)
	ctx := context.Background()
	fill := func(w *stateRunWriter, n int) {
		for i := 0; i < n; i++ {
			must(w.add([]byte(fmt.Sprintf("i%08d", i)), binary.AppendUvarint(nil, uint64(i))))
		}
		for i := 0; i < n; i++ {
			must(w.add([]byte(fmt.Sprintf("k%08d", i)), (stateLatest{off: int64(i), time: int64(i), val: lines[i%len(lines)]}).encode()))
		}
	}
	for _, n := range []int{3, 20000, 300000} {
		stock := newStateRunWriter()
		fill(stock, n)
		b, old := stock.finish()
		old.Written = uint64(n)
		for _, lim := range []int64{int64(len(b)) + 1, int64(len(b)) - 1, 1} {
			w := newAdaptiveStateRunWriter(lim)
			fill(w, n)
			r, e := c.putRunWriter(ctx, w, uint64(n))
			must(e)
			if (w.spool != nil) != (int64(len(b)) > lim) {
				t.Fatal("threshold", lim, len(b))
			}
			if r != old {
				t.Fatal("row", r, old)
			}
			_, got, e := c.whole(ctx, r)
			must(e)
			if !bytes.Equal(b, got) {
				t.Fatal("exact content")
			}
			if w.spool != nil {
				name := w.spool.Name()
				w.close()
				if _, e = os.Stat(name); !os.IsNotExist(e) {
					t.Fatal("spool leaked", e)
				}
			}
			w.close()
		}
	}
	// Real temporary creation failure preserves the memory path.
	t.Setenv("TMPDIR", filepath.Join(tmp, "missing"))
	w := newAdaptiveStateRunWriter(1)
	fill(w, 20)
	r, e := c.putRunWriter(ctx, w, 8)
	must(e)
	if w.spool != nil || !w.spoolDisabled || r.Size <= 1 {
		t.Fatal("creation fallback")
	}
	w.close()
	t.Setenv("TMPDIR", tmp)
	// Cancellation before upload and actual receiver refusal may not publish state/cache.
	w = newAdaptiveStateRunWriter(1)
	fill(w, 2000)
	name := w.spool.Name()
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	before := c.stats.RunsWritten
	if _, e = c.putRunWriter(cancelCtx, w, 3); e == nil || c.stats.RunsWritten != before {
		t.Fatal("cancel", e)
	}
	w.close()
	if _, e = os.Stat(name); !os.IsNotExist(e) {
		t.Fatal("cancel cleanup", e)
	}
	w = newAdaptiveStateRunWriter(1)
	fill(w, 2000)
	name = w.spool.Name()
	refuse.Store(true)
	if _, e = c.putRunWriter(ctx, w, 3); e == nil || c.stats.RunsWritten != before {
		t.Fatal("rejection", e)
	}
	refuse.Store(false)
	w.close()
	if _, e = os.Stat(name); !os.IsNotExist(e) {
		t.Fatal("rejection cleanup", e)
	}
	w = newAdaptiveStateRunWriter(1)
	fill(w, 2000)
	name = w.spool.Name()
	must(w.spool.Close())
	if _, e = c.putRunWriter(ctx, w, 4); e == nil || c.stats.RunsWritten != before {
		t.Fatal("closed write", e)
	}
	w.close()
	if _, e = os.Stat(name); !os.IsNotExist(e) {
		t.Fatal("write cleanup", e)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
