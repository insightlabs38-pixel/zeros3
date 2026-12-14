package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func ma3115CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA3115Applied(t *testing.T) {
	for _, txn := range []bool{false, true} {
		t.Run(fmt.Sprintf("txn=%v", txn), func(t *testing.T) {
			df56Writer(t, txn)
			s, ts, sign := z209Server(t, "us-east-1")
			if s.txnOn() != txn {
				t.Fatal("publication fixture mismatch")
			}
			want := []byte("exact archive fixture body")
			mustOK(t, s.CreateBucket("reads"))
			_, e := s.PutObject("reads", "holdout", want, "application/octet-stream", nil)
			mustOK(t, e)
			var archived [][2]string
			var exact int
			for _, c := range []struct {
				name  string
				n     int
				mixed bool
			}{
				{"small", 16, false}, {"standard", 128, false}, {"mixed-read", 128, true},
			} {
				keys := make([]string, c.n)
				for i := range keys {
					if c.name == "small" {
						keys[i] = fmt.Sprint(i)
					} else {
						keys[i] = fmt.Sprintf("history/%s/%04d", strings.Repeat("module/", 16), i)
					}
				}
				payload := deleteRequestXML(false, keys...)
				var expected string
				for batch := 0; batch < 3; batch++ {
					b := fmt.Sprintf("%s-%d", c.name, batch)
					mustOK(t, s.CreateBucket(b))
					for _, k := range keys {
						_, e := s.PutObject(b, k, want, "application/octet-stream", nil)
						mustOK(t, e)
					}
					var getLatency []int64
					var wg sync.WaitGroup
					start := make(chan struct{})
					var readTime [4][8]int64
					if c.mixed {
						for reader := 0; reader < len(readTime); reader++ {
							wg.Go(func() {
								<-start
								for i := range readTime[reader] {
									tm := time.Now()
									c, body := z209Do(t, ts, sign, http.MethodGet, "/reads/holdout", nil)
									readTime[reader][i] = time.Since(tm).Nanoseconds()
									if c != 200 || !bytes.Equal([]byte(body), want) {
										t.Error("concurrent signed read changed", c)
									}
								}
							})
						}
					}
					runtime.GC()
					var before, after runtime.MemStats
					s.journal.mu.Lock()
					frameStart := s.journal.nextSeq
					s.journal.mu.Unlock()
					runtime.ReadMemStats(&before)
					initial, cpu := time.Now(), ma3115CPU()
					close(start)
					code, body := z209Do(t, ts, sign, http.MethodPost, "/"+b+"?delete", payload)
					elapsed := time.Since(initial)
					wg.Wait()
					spent := ma3115CPU() - cpu
					runtime.ReadMemStats(&after)
					if code != 200 || strings.Contains(body, "<Error>") {
						t.Fatalf("signed batch status %d", code)
					}
					if expected == "" {
						expected = body
					}
					if body != expected {
						t.Fatal("same request emitted different wire bytes")
					}
					s.journal.mu.Lock()
					frameEnd := s.journal.nextSeq
					s.journal.mu.Unlock()
					if frameEnd-frameStart != uint64(c.n) {
						t.Fatal("unexpected durable frame count", frameEnd-frameStart)
					}
					for _, k := range []string{keys[0], keys[len(keys)-1]} {
						if _, _, e := s.HeadObject(b, k); !errors.Is(e, errNoSuchKey) {
							t.Fatal("not deleted", e)
						}
						archived = append(archived, [2]string{b, k})
					}
					var readP95 int64
					if c.mixed {
						for _, rows := range readTime {
							getLatency = append(getLatency, rows[:]...)
						}
						slices.Sort(getLatency)
						readP95 = getLatency[(95*len(getLatency)-1)/100]
					}
					t.Logf("MA3115_BATCH txn=%t lane=%s batch=%d wire=%x cpu=%d ns=%d bytes=%d allocs=%d read_p95=%d",
						txn, c.name, batch, sha256.Sum256([]byte(body)), spent, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, readP95)
					exact++
				}
			}
			mustOK(t, s.Close())
			re, e := OpenStore(s.root)
			mustOK(t, e)
			defer re.Close()
			for _, p := range archived {
				vs, head, e := re.ListVersions(p[0], p[1])
				mustOK(t, e)
				if head != nil || len(vs) != 1 || vs[0].reason != historyReasonDeleted {
					t.Fatal("not exactly one archived version", p)
				}
				m, e := re.readVerifiedManifest(vs[0].manifestUUID, vs[0].manifestSHA256)
				mustOK(t, e)
				body, e := re.readManifestRange(m, byteRange{start: 0, end: vs[0].size - 1})
				mustOK(t, e)
				if !bytes.Equal(body, want) {
					t.Fatal("archive payload changed after reopen")
				}
			}
			t.Logf("MA3115 exact signed batches=%d archived=%d txn=%t", exact, len(archived), txn)
		})
	}
}
