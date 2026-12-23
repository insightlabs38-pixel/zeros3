package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogCommit173(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	prevWait, prevHook := backlog173Wait, testHook
	defer func() { backlog173Wait, testHook = prevWait, prevHook }()
	for _, writers := range []int{1, 2, 4} {
		for rep := 0; rep < 2; rep++ {
			for k := 0; k < 3; k++ {
				wait := []time.Duration{0, 100 * time.Microsecond, 300 * time.Microsecond}[(rep+k)%3]
				t.Run(fmt.Sprintf("%d/%d/%s", writers, rep, wait), func(t *testing.T) {
					dir, e := os.MkdirTemp(root, "commit173-")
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
					var commits atomic.Int64
					testHook = func(point string) {
						if point == hookAfterJournalWriteBeforeSync {
							commits.Add(1)
						}
					}
					backlog173Wait = wait
					const count = 128
					ready := make(chan struct{})
					var wg sync.WaitGroup
					lats := make([][]int64, writers)
					errs := make([]error, writers)
					at, cpu := time.Now(), heat93CPU()
					for w := range writers {
						wg.Add(1)
						go func(w int) {
							defer wg.Done()
							<-ready
							for i := 0; i < count; i++ {
								off := (w*count + i) * 1531
								q := raw[off : off+1024]
								key := fmt.Sprintf("w%d/%03d", w, i)
								start := time.Now()
								done := s.beginOp()
								ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(len(q)), overlapFlush: true})
								if e == nil {
									_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
								}
								done()
								if e != nil {
									errs[w] = e
									return
								}
								lats[w] = append(lats[w], time.Since(start).Nanoseconds())
								time.Sleep(250 * time.Microsecond)
							}
						}(w)
					}
					close(ready)
					wg.Wait()
					wall, used := time.Since(at), heat93CPU()-cpu
					for _, e := range errs {
						if e != nil {
							t.Fatal(e)
						}
					}
					var lat []int64
					for _, x := range lats {
						lat = append(lat, x...)
					}
					slices.Sort(lat)
					if len(lat) != count*writers {
						t.Fatal("missing puts")
					}
					t.Logf("writers=%d rep=%d requested_window=%s PUTs=%d durable_groups=%d wall=%s CPU=%s p50_ns=%d p95_ns=%d p99_ns=%d", writers, rep, wait, len(lat), commits.Load(), wall, used, lat[len(lat)/2], lat[len(lat)*95/100], lat[len(lat)*99/100])
					testHook = prevHook
					backlog173Wait = 0
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for w := range writers {
						for i := range count {
							key := fmt.Sprintf("w%d/%03d", w, i)
							off := (w*count + i) * 1531
							q := raw[off : off+1024]
							o, e := s.lookupObject("b", key)
							if e != nil {
								t.Fatal(e)
							}
							m, e := s.servedManifest(o.manifestUUID, o.manifestSHA256)
							if e != nil {
								t.Fatal(e)
							}
							r := s.openBodyReaderFor(m, byteRange{0, 1023}, false)
							var got []byte
							for {
								p, e := r.next()
								if e == io.EOF {
									break
								}
								if e != nil {
									r.close()
									t.Fatal(e)
								}
								got = append(got, p...)
							}
							r.close()
							if !bytes.Equal(got, q) {
								t.Fatal("committed body differs", key)
							}
						}
					}
					heat93Verify(t, s)
				})
			}
		}
	}
}
