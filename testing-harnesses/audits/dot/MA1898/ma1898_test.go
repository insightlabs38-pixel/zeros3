//go:build linux

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func ma1898CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA1898AuthorityWorkersUnderSignedLoad(t *testing.T) {
	defer func() { ma1898Mode = 0 }()
	source, e := os.ReadFile(os.Getenv("MA1898_CORPUS"))
	mustOK(t, e)
	for _, plan := range []struct {
		name            string
		width, families int
	}{
		{"small", 110 << 10, 7}, {"wide", 1650 << 10, 5},
	} {
		t.Run(plan.name, func(t *testing.T) {
			l := newAuthLab(t)
			for family := range plan.families {
				off := (family * 391003) % (len(source) - plan.width)
				b := bytes.Clone(source[off : off+plan.width])
				for ver := range 4 {
					l.put(fmt.Sprintf("f%d/v%d", family, ver), b)
					b = b5Mutate(b, uint64(1010+family*99+ver), 7)
				}
			}
			l.reclaim()
			rep := l.migrate(AuthPolicy{MaxDepth: 2, MaxBases: 1, MinSaving: .01, MinObject: 16 << 10, AllowDelta: true, NoReadCost: true})
			if rep.Admitted < plan.families {
				t.Fatal("insufficient authored body coverage", rep.Admitted)
			}
			l.reclaim()
			l.exact("initial exact check")
			gold, e := l.s.Verify(true)
			mustOK(t, e)
			if gold.AuthoritiesVerified < plan.families {
				t.Fatal("not enough bases verified")
			}
			want, e := json.Marshal(gold)
			mustOK(t, e)
			keys := make([]string, 0, len(l.want))
			for k := range l.want {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			h, sig := newTestServerAndSignerFor(t, l.s)
			for round := range 4 {
				for step := range 2 {
					ma1898Mode = 1 + ((round + step) % 2)
					runtime.GC()
					start := make(chan struct{})
					var done sync.WaitGroup
					var ready sync.WaitGroup
					var fail, overlap atomic.Int64
					var active atomic.Bool
					var epoch time.Time
					const per = 160
					var scheduled, service [2 * per]int64
					done.Add(2)
					ready.Add(2)
					for lane := range 2 {
						go func() {
							defer done.Done()
							ready.Done()
							<-start
							for i := range per {
								due := epoch.Add(time.Duration(i)*1300*time.Microsecond + time.Duration(lane)*350*time.Microsecond)
								if d := time.Until(due); d > 0 {
									time.Sleep(d)
								}
								key := keys[(i*7+lane)%len(keys)]
								obj := l.want[key]
								off := (i*557 + lane*709) % (len(obj) - 4096)
								uri := "/b/" + key
								q := httptest.NewRequest(http.MethodGet, uri, nil)
								q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
								signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
								w := httptest.NewRecorder()
								in := active.Load()
								begin := time.Now()
								h.ServeHTTP(w, q)
								end := time.Now()
								service[lane*per+i] = end.Sub(begin).Nanoseconds()
								scheduled[lane*per+i] = end.Sub(due).Nanoseconds()
								if in && active.Load() {
									overlap.Add(1)
								}
								if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), obj[off:off+4096]) {
									fail.Add(1)
								}
							}
						}()
					}
					ready.Wait()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c0 := ma1898CPU(t)
					epoch = time.Now()
					close(start)
					var verifyNS int64
					for iter := range 2 {
						due := epoch.Add(time.Duration(iter) * 120 * time.Millisecond)
						if left := time.Until(due); left > 0 {
							time.Sleep(left)
						}
						active.Store(true)
						before := time.Now()
						report, e := l.s.Verify(true)
						mustOK(t, e)
						verifyNS += time.Since(before).Nanoseconds()
						active.Store(false)
						got, e := json.Marshal(report)
						mustOK(t, e)
						if !bytes.Equal(want, got) {
							t.Fatal("concurrent complete Verify differed")
						}
					}
					done.Wait()
					overall := time.Since(epoch).Nanoseconds()
					cpu := ma1898CPU(t) - c0
					runtime.ReadMemStats(&b)
					if fail.Load() != 0 || overlap.Load() < 16 {
						t.Fatal("invalid signed load", fail.Load(), overlap.Load())
					}
					slices.Sort(scheduled[:])
					slices.Sort(service[:])
					i := (len(service)*95 - 1) / 100
					t.Logf("MA1898 row shape=%s rep=%d mode=%d bodies=%d verify_ns=%d total_ns=%d cpu_ns=%d alloc=%d p95_ns=%d service95_ns=%d overlap=%d", plan.name, round, ma1898Mode, gold.AuthoritiesVerified, verifyNS, overall, cpu, b.TotalAlloc-a.TotalAlloc, scheduled[i], service[i], overlap.Load())
				}
			}
		})
	}
}
