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
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeLargeMerge2256(t *testing.T) {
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
							r, e = c.mergeStock2256(ctx, sp, runs, 10)
						} else {
							r, e = c.merge(ctx, sp, runs, 10)
						}
						elapsed := time.Since(start)
						if arm == 1 && e == nil {
							if c.stats.Requests <= 4 {
								t.Fatal("large dispatcher did not use bounded windows", c.stats)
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

func TestBacklogNativeSmallMerge2256(t *testing.T) {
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
							r, e = c.mergeStock2256(ctx, sp, runs, 10)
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
