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

func TestLR107NativeAckGaps(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, c := range []struct {
		kind    string
		workers int
	}{{"parts", 1}, {"parts", 8}, {"parts", 32}, {"roots", 32}, {"mixed", 32}, {"part-heavy", 32}} {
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
			for rep := range 5 {
				for offset := range 4 {
					mode := (rep + offset) % 4
					s.partBatch169 = mode%2 != 0
					flushDelay106.Store(0)
					markDelay106.Store(0)
					if mode >= 2 {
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
					statuses := make([]error, c.workers)
					start := make(chan struct{})
					for w := range c.workers {
						g.Go(func() {
							<-start
							for i := w; i < n; i += c.workers {
								now := time.Now()
								var e error
								if c.kind == "parts" || c.kind == "mixed" && i%2 == 0 || c.kind == "part-heavy" && i%4 != 3 {
									_, e = s.commitPart(bucket, ab, id, i+1, recipes[i%len(recipes)])
								} else {
									_, e = s.PutObject(bucket, fmt.Sprintf("%s-%d", ab, i), []byte("same body"), "text/plain", nil)
								}
								durations[i] = time.Since(now).Nanoseconds()
								if e != nil {
									statuses[w] = e
									return
								}
							}
						})
					}
					flushCalls106.Store(0)
					flushNanos106.Store(0)
					markCalls106.Store(0)
					markNanos106.Store(0)
					type row struct {
						kind string
						host bool
						gap  int64
					}
					obs := make([]row, 0, n)
					traceAck107 = func(r *rootCommitReq, released time.Time, host bool) {
						if len(obs) >= n {
							panic("unexpected extra queue operation")
						}
						gap := released.Sub(r.trace107At).Nanoseconds()
						if r.trace107At.IsZero() || gap < 0 {
							panic("missing commit stage")
						}
						kind := "root"
						if r.trace107Part {
							kind = "part"
						}
						obs = append(obs, row{kind, host, gap})
					}
					traceSync106.Store(true)
					now := time.Now()
					close(start)
					g.Wait()
					elapsed := time.Since(now).Nanoseconds()
					traceSync106.Store(false)
					traceAck107 = nil
					if len(obs) != n {
						t.Fatalf("captured %d of %d", len(obs), n)
					}
					for _, lane := range []string{"part", "root"} {
						for _, hosts := range []bool{false, true} {
							var gaps []int64
							over100, over1000 := 0, 0
							for _, r := range obs {
								if r.kind != lane || r.host != hosts {
									continue
								}
								gaps = append(gaps, r.gap)
								if r.gap >= 100000 {
									over100++
								}
								if r.gap >= 1000000 {
									over1000++
								}
							}
							if len(gaps) == 0 {
								continue
							}
							slices.Sort(gaps)
							l := len(gaps)
							fmt.Printf("LR107GAP %s %d %d %d %s %t %d %d %d %d %d %d\n", c.kind, c.workers, rep, mode, lane, hosts, l, gaps[l/2], gaps[(95*l+99)/100-1], gaps[l-1], over100, over1000)
						}
					}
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
					slices.Sort(durations)
					fmt.Printf("LR107ACK %s %d %d %d %d %d %d %d %d %d %d %d %d\n", c.kind, c.workers, rep, mode, n, elapsed, durations[n/2], durations[(95*n+99)/100-1], a, b, d, eDur, after.Size()-back.Size())
				}
			}
		})
	}
}
