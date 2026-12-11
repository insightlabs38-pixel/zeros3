package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1640CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA1640BucketRuns(t *testing.T) {
	defer func() { ma1640Experiment = 0 }()
	for _, lane := range []struct {
		name          string
		buckets, keys int
		history       bool
	}{{"one", 1, 8192, false}, {"many", 128, 32, false}, {"history", 8, 256, true}} {
		t.Run(lane.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			data := []byte("release object identity")
			old := []byte("previous release object identity")
			for j := range lane.buckets {
				bucket := fmt.Sprintf("release-%04d", j)
				mustOK(t, s.CreateBucket(bucket))
				for k := range lane.keys {
					key := fmt.Sprintf("source/deep/shared-prefix/part-%08d", k)
					if lane.history {
						_, e = s.PutObject(bucket, key, old, "text/plain", nil)
						mustOK(t, e)
					}
					_, e = s.PutObject(bucket, key, data, "text/plain", nil)
					mustOK(t, e)
				}
			}
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			for pair := range 7 {
				for _, trial := range []int{pair % 3, (pair + 1) % 3, (pair + 2) % 3} {
					ma1640Experiment = trial
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, wall := ma1640CPU(t), time.Now()
					s, e = openStore(dir, false, true)
					ns, wns := ma1640CPU(t)-cpu, time.Since(wall).Nanoseconds()
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if s.ns.gen == nil {
						t.Fatal("failed to reopen actual checkpoint")
					}
					h, signer := newTestServerAndSignerFor(t, s)
					for _, j := range []int{0, lane.buckets / 2, lane.buckets - 1} {
						bucket := fmt.Sprintf("release-%04d", j)
						u := "/" + bucket + "/" + fmt.Sprintf("source/deep/shared-prefix/part-%08d", lane.keys-1)
						req := httptest.NewRequest(http.MethodGet, u, nil)
						signTestRequest(t, req, signer, u, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, req)
						if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), data) {
							t.Fatal("exact signed reopen failed", w.Code)
						}
						list, e := s.ListObjectsV2(bucket, "", "", "", 1000)
						mustOK(t, e)
						if len(list.contents) != min(1000, lane.keys) || list.truncated != (lane.keys > 1000) {
							t.Fatal("changed list count")
						}
					}
					t.Logf("MA1640 row lane=%s pair=%d trial=%d pages=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d", lane.name, pair, trial, s.ns.gen.reads.Load(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ns, wns)
					mustOK(t, s.Close())
				}
			}
		})
	}
}
