package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func av391Read(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	e, m, err := s.headServed("b", key)
	if err != nil {
		t.Fatal(key, err)
	}
	b, err := s.readServedRange(m, 0, int64(len(want)))
	if err != nil || e.size != int64(len(want)) || !bytes.Equal(b, want) {
		t.Fatal("exact body", key, e.size, len(want), err)
	}
}
func av391OK(t *testing.T, r []ObjectAppendOutcome) {
	t.Helper()
	for i, x := range r {
		if x.Err != nil || x.ManifestUUID == "" || x.ManifestSHA256 == ([32]byte{}) {
			t.Fatal(i, x.Err)
		}
	}
}
func TestBacklogAppendVector391Semantics(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	av391OK(t, s.AppendObjects([]ObjectAppendItem{
		{Bucket: "b", Key: "a", Data: []byte("one"), ContentType: "text/plain", Metadata: map[string]string{"test": "one"}},
		{Bucket: "b", Key: "b", Data: []byte("two")},
		{Bucket: "b", Key: "a", Offset: 3, Data: []byte("three"), ContentType: "application/ignored"},
		{Bucket: "b", Key: "empty"},
	}))
	av391Read(t, s, "a", []byte("onethree"))
	av391Read(t, s, "b", []byte("two"))
	av391Read(t, s, "empty", nil)
	_, m, e := s.headServed("b", "a")
	if e != nil || m.man.ContentType != "text/plain" || len(m.man.Metadata) != 1 {
		t.Fatal("original metadata", e, m.man.ContentType, m.man.Metadata)
	}
	a, _ := s.lookupObject("b", "a")
	outcome := s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Offset: 0, Data: []byte("stale")}, {Bucket: "b", Key: "a", Offset: 8}, {Bucket: "missing", Key: "fail", Data: []byte("x")}, {Bucket: "b", Key: "c", Data: []byte("good")}})
	if !errors.Is(outcome[0].Err, errInvalidWriteOffset) || outcome[1].Err != nil || outcome[1].ManifestSHA256 != a.manifestSHA256 || outcome[2].Err == nil || outcome[3].Err != nil {
		t.Fatal("per-item outcomes", outcome)
	}
	big := bytes.Repeat([]byte("large ordinary streamed append\n"), 50000)
	av391OK(t, s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "big", Data: big}, {Bucket: "b", Key: "c", Offset: 4, Data: []byte(" tail")}}))
	av391Read(t, s, "big", big)
	av391Read(t, s, "c", []byte("good tail"))
	// Concurrent distinct-vector and ordinary append to one current root:
	// only one exact offset extension can publish.
	for i := 0; i < 16; i++ {
		key := fmt.Sprintf("race/%d", i)
		av391OK(t, s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: key, Data: []byte("base")}}))
		var one, two error
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			one = s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: key, Offset: 4, Data: []byte("A")}})[0].Err
		}()
		go func() {
			defer wg.Done()
			<-start
			done := s.beginOp()
			defer done()
			_, two = s.appendObject(appendRequest{bucket: "b", key: key, off: 4, size: 1}, bytes.NewReader([]byte("B")))
		}()
		close(start)
		wg.Wait()
		if (one == nil) == (two == nil) {
			t.Fatal("one winner", one, two)
		}
		want := []byte("baseA")
		if two == nil {
			want = []byte("baseB")
		}
		av391Read(t, s, key, want)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	av391Read(t, s, "a", []byte("onethree"))
	av391Read(t, s, "big", big)
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	shared, e := OpenStoreShared(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer shared.Close()
	if r := shared.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Offset: 8, Data: []byte("no")}}); r[0].Err == nil {
		t.Fatal("read-only append")
	}
	av391Read(t, shared, "a", []byte("onethree"))
}
func TestBacklogAppendVector391CutsHelper(t *testing.T) {
	dir := os.Getenv("AV391_DIR")
	if dir == "" {
		return
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	point := os.Getenv("AV391_POINT")
	testHook = func(p string) {
		if p == point {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
	}
	av391OK(t, s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Offset: 4, Data: []byte("A")}, {Bucket: "b", Key: "b", Offset: 4, Data: []byte("B")}}))
	t.Fatal("cut not reached")
}
func TestBacklogAppendVector391Cuts(t *testing.T) {
	for _, point := range []string{hookAfterManifestPublished, hookAfterJournalSync, hookAfterApplyBeforeResponse} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			av391OK(t, s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Data: []byte("base")}, {Bucket: "b", Key: "b", Data: []byte("base")}}))
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogAppendVector391CutsHelper$")
			cmd.Env = append(os.Environ(), "AV391_DIR="+dir, "AV391_POINT="+point)
			output, e := cmd.CombinedOutput()
			var ee *exec.ExitError
			if !errors.As(e, &ee) || !ee.Sys().(syscall.WaitStatus).Signaled() {
				t.Fatal("cut not reached", e, string(output))
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if point == hookAfterManifestPublished {
				av391Read(t, s, "a", []byte("base"))
				av391Read(t, s, "b", []byte("base"))
				av391OK(t, s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Offset: 4, Data: []byte("A")}, {Bucket: "b", Key: "b", Offset: 4, Data: []byte("B")}}))
			} else {
				out := s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Offset: 4, Data: []byte("A")}, {Bucket: "b", Key: "b", Offset: 4, Data: []byte("B")}})
				if !errors.Is(out[0].Err, errInvalidWriteOffset) || !errors.Is(out[1].Err, errInvalidWriteOffset) {
					t.Fatal("committed offsets", out)
				}
			}
			av391Read(t, s, "a", []byte("baseA"))
			av391Read(t, s, "b", []byte("baseB"))
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal(e, vr.Issues)
			}
		})
	}
}
func TestBacklogAppendVector391Economics(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, streams := range []int{4, 16, 32} {
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				batch := (j+rep)%2 == 1
				dir, e := os.MkdirTemp(root, "append391-")
				if e != nil {
					t.Fatal(e)
				}
				func() {
					defer os.RemoveAll(dir)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					var groups atomic.Int64
					old := testHook
					defer func() { testHook = old }()
					testHook = func(p string) {
						if p == hookAfterJournalWriteBeforeSync {
							groups.Add(1)
						}
					}
					const rounds = 24
					const piece = 1024
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					for i := range rounds {
						parts := make([]ObjectAppendItem, streams)
						for w := range parts {
							start := w*rounds*piece + i*piece
							parts[w] = ObjectAppendItem{Bucket: "b", Key: fmt.Sprintf("stream/%03d", w), Offset: int64(i * piece), Data: raw[start : start+piece]}
						}
						if batch {
							av391OK(t, s.AppendObjects(parts))
						} else {
							err := make([]error, streams)
							start := make(chan struct{})
							var wg sync.WaitGroup
							for k, p := range parts {
								wg.Add(1)
								go func() {
									defer wg.Done()
									<-start
									done := s.beginOp()
									defer done()
									_, err[k] = s.appendObject(appendRequest{bucket: p.Bucket, key: p.Key, off: p.Offset, size: piece, contentType: "application/octet-stream"}, bytes.NewReader(p.Data))
								}()
							}
							close(start)
							wg.Wait()
							for _, e := range err {
								if e != nil {
									t.Fatal(e)
								}
							}
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					testHook = old
					t.Logf("streams=%d rep=%d explicit_group=%t appends=%d native_groups=%d wall=%v allocated=%d", streams, rep, batch, streams*rounds, groups.Load(), wall, m1.TotalAlloc-m0.TotalAlloc)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for w := range streams {
						start := w * rounds * piece
						av391Read(t, s, fmt.Sprintf("stream/%03d", w), raw[start:start+rounds*piece])
					}
					vr, e := s.Verify(true)
					if e != nil || !vr.OK() {
						t.Fatal(e, vr.Issues)
					}
				}()
			}
		}
	}
}

func TestBacklogAppendVector391SeparatePublication(t *testing.T) {
	old := pubAblate
	pubAblate.serialCommit = true
	defer func() { pubAblate = old }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if s.txnOn() {
		t.Fatal("expected ordinary manifest/journal publication")
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	av391OK(t, s.AppendObjects([]ObjectAppendItem{{Bucket: "b", Key: "a", Data: []byte("first")}, {Bucket: "b", Key: "b", Data: []byte("other")}}))
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	av391Read(t, s, "a", []byte("first"))
	av391Read(t, s, "b", []byte("other"))
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
}
