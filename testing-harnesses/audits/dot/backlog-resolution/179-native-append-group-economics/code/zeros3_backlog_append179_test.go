package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogAppend179Groups(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, streams := range []int{4, 16, 32} {
		for rep := 0; rep < 2; rep++ {
			for _, parallel := range []bool{rep%2 == 1, rep%2 == 0} {
				t.Run(fmt.Sprintf("%d/%d/%t", streams, rep, parallel), func(t *testing.T) {
					dir, e := os.MkdirTemp(root, "append179-")
					if e != nil {
						t.Fatal(e)
					}
					defer os.RemoveAll(dir)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					const rounds = 48
					const piece = 1024
					var groups atomic.Int64
					old := testHook
					defer func() { testHook = old }()
					testHook = func(point string) {
						if point == hookAfterJournalWriteBeforeSync {
							groups.Add(1)
						}
					}
					add := func(w, i int) (time.Duration, error) {
						key := fmt.Sprintf("stream/%03d", w)
						off := i * piece
						start := w * (rounds * piece)
						at := time.Now()
						done := s.beginOp()
						o, e := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(off), size: piece, id: fmt.Sprintf("%d/%d", w, i)}, bytes.NewReader(raw[start+off:start+off+piece]))
						done()
						if e == nil && o.size != int64(off+piece) {
							e = fmt.Errorf("size mismatch")
						}
						return time.Since(at), e
					}
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					started := time.Now()
					lats := make([]time.Duration, streams*rounds)
					for i := range rounds {
						if !parallel {
							for w := range streams {
								d, e := add(w, i)
								if e != nil {
									t.Fatal(e)
								}
								lats[i*streams+w] = d
							}
						} else {
							var wg sync.WaitGroup
							errs := make([]error, streams)
							start := make(chan struct{})
							for w := range streams {
								wg.Add(1)
								go func() { defer wg.Done(); <-start; lats[i*streams+w], errs[w] = add(w, i) }()
							}
							close(start)
							wg.Wait()
							for _, e := range errs {
								if e != nil {
									t.Fatal(e)
								}
							}
						}
					}
					elapsed := time.Since(started)
					runtime.ReadMemStats(&after)
					slices.Sort(lats)
					testHook = old
					t.Logf("streams=%d rep=%d parallel=%t appends=%d groups=%d wall=%s p50=%s p95=%s p99=%s alloc_bytes=%d", streams, rep, parallel, len(lats), groups.Load(), elapsed, lats[len(lats)/2], lats[len(lats)*95/100], lats[len(lats)*99/100], after.TotalAlloc-before.TotalAlloc)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for w := range streams {
						key := fmt.Sprintf("stream/%03d", w)
						_, m, e := s.headServed("b", key)
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, 0, rounds*piece)
						start := w * rounds * piece
						if e != nil || !bytes.Equal(got, raw[start:start+rounds*piece]) {
							t.Fatal("body mismatch", key, e)
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
				})
			}
		}
	}
}
