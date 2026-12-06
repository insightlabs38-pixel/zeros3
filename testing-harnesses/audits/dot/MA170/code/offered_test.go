package main

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestMA170OfferedPanel(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, c := range []struct {
		kind    string
		workers int
	}{{"mixed", 8}, {"mixed", 24}, {"part-heavy", 24}} {
		t.Run(fmt.Sprintf("%s-%d", c.kind, c.workers), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			const bucket = "flush-lanes"
			if e = s.CreateBucket(bucket); e != nil {
				t.Fatal(e)
			}
			id, e := s.CreateMultipartUpload(bucket, "replay", "text/plain", nil)
			if e != nil {
				t.Fatal(e)
			}
			for k := 0; k < 3; k++ {
				b := make([]byte, 11<<20)
				_, _ = rand.New(rand.NewSource(int64(51006 + k))).Read(b)
				if _, e = s.UploadPart(bucket, "replay", id, k+1, b); e != nil {
					t.Fatal(e)
				}
			}
			members, e := s.ListParts(bucket, "replay", id)
			if e != nil {
				t.Fatal(e)
			}
			var recipes []ingestResult
			for _, p := range members {
				v, e := hex.DecodeString(p.etag)
				if e != nil {
					t.Fatal(e)
				}
				g := ingestResult{size: p.size, chunks: p.chunks}
				copy(g.etagMD5[:], v)
				recipes = append(recipes, g)
			}
			s.sealSegments()
			for rep := range 6 {
				for offset := range 6 {
					mode := (rep + offset) % 6
					s.partBatch169 = true
					s.releaseSlice170 = uint8(mode % 3)
					flushDelay106.Store(0)
					markDelay106.Store(0)
					if mode >= 3 {
						flushDelay106.Store(int64(250 * time.Microsecond))
					}
					ab := fmt.Sprintf("item-%d-%d", rep, mode)
					id, e := s.CreateMultipartUpload(bucket, ab, "text/plain", nil)
					if e != nil {
						t.Fatal(e)
					}
					path := filepath.Join(s.root, "journal", "visibility.log")
					back, e := os.Stat(path)
					if e != nil {
						t.Fatal(e)
					}
					const n = 144
					durations := make([]int64, n)
					var g sync.WaitGroup
					statuses := make([]error, n)
					sendLag := make([]int64, n)
					flushCalls106.Store(0)
					flushNanos106.Store(0)
					markCalls106.Store(0)
					markNanos106.Store(0)
					traceSync106.Store(true)
					now := time.Now()
					const interval = 4 * time.Millisecond
					for b := 0; b < n; b += c.workers {
						deadline := now.Add(time.Duration(b/c.workers) * interval)
						if left := time.Until(deadline); left > 0 {
							time.Sleep(left)
						}
						for i := b; i < min(b+c.workers, n); i++ {
							g.Go(func() {
								sendLag[i] = time.Since(deadline).Nanoseconds()
								var e error
								if c.kind == "mixed" && i%2 == 0 || c.kind == "part-heavy" && i%4 != 3 {
									_, e = s.commitPart(bucket, ab, id, i+1, recipes[i%len(recipes)])
								} else {
									_, e = s.PutObject(bucket, fmt.Sprintf("%s-%d", ab, i), []byte("same body"), "text/plain", nil)
								}
								statuses[i] = e
								durations[i] = time.Since(deadline).Nanoseconds()
							})
						}
					}
					g.Wait()
					slices.Sort(sendLag)
					fmt.Printf("MA170LAG %s %d %d %d %d\n", c.kind, c.workers, rep, mode, sendLag[(95*n+99)/100-1])
					elapsed := time.Since(now).Nanoseconds()
					traceSync106.Store(false)
					a := flushCalls106.Load()
					b := flushNanos106.Load()
					d := markCalls106.Load()
					eDur := markNanos106.Load()
					for _, e := range statuses {
						if e != nil {
							t.Fatal(e)
						}
					}
					after, e := os.Stat(path)
					if e != nil {
						t.Fatal(e)
					}
					if c.kind == "mixed" || c.kind == "part-heavy" {
						for lane := range 2 {
							class := make([]int64, 0, n/2)
							for i := range n {
								which := 1
								if c.kind == "mixed" && i%2 == 0 || c.kind == "part-heavy" && i%4 != 3 {
									which = 0
								}
								if which == lane {
									class = append(class, durations[i])
								}
							}
							slices.Sort(class)
							fmt.Printf("MA170OCLASS %s %d %d %d %d %d %d\n", c.kind, c.workers, rep, mode, lane, class[len(class)/2], class[(95*len(class)+99)/100-1])
						}
					}
					slices.Sort(durations)
					fmt.Printf("MA170OFFER %s %d %d %d %d %d %d %d %d %d %d %d %d\n", c.kind, c.workers, rep, mode, n, elapsed, durations[n/2], durations[(95*n+99)/100-1], a, b, d, eDur, after.Size()-back.Size())
				}
			}
		})
	}
}
