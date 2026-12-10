package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma979Mode atomic.Int64

func ma979CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA979SQLiteConcurrent(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "checked native route in test only")
	data, e := os.ReadFile("../../ma974/data/audit-4096.db")
	mustOK(t, e)
	s := repOpenStore(t, repModePrefer)
	_, e = s.PutObject("b", "sqlite", data, "application/x-sqlite3", nil)
	mustOK(t, e)
	ent, man := repManifestOf(t, s, "b", "sqlite")
	if !repHasRoot(s, ent.manifestUUID) {
		t.Fatal("native fixture representation missing")
	}
	proof, e := s.repOpenReader(man, byteRange{0, int64(len(data) - 1)})
	mustOK(t, e)
	if !bytes.Equal(repCollectReader(t, proof), data) {
		t.Fatal("native whole proof differed")
	}
	c := Credentials{AccessKeyID: "MA979_LOCAL", SecretAccessKey: "local-fixture-only"}
	sign := testSigner{accessKey: c.AccessKeyID, secretKey: c.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(s, c, "us-east-1"))
	defer srv.Close()
	type task struct {
		r         *http.Request
		lo, n     int
		lenHeader string
		sum       [32]byte
	}
	const each = 20
	for _, workers := range []int{2, 8} {
		for round := range 5 {
			for ab := range 3 {
				arm := (round + ab) % 3
				ma979Mode.Store(int64(arm))
				jobs := make([][]task, workers)
				for w := range jobs {
					for j := range each {
						n := 4096
						if (w+j)%5 == 0 {
							n = 64 << 10
						}
						lo := ((j*2097 + w*3211 + 127) % (len(data) - n))
						req := mustSignedRequest(t, sign, http.MethodGet, srv.URL+"/b/sqlite", nil)
						req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+n-1))
						jobs[w] = append(jobs[w], task{req, lo, n, fmt.Sprintf("bytes %d-%d/%d", lo, lo+n-1, len(data)), sha256.Sum256(data[lo : lo+n])})
					}
				}
				var a, z runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				n0 := s.rep.rangeReads.Load()
				var wg sync.WaitGroup
				start := make(chan struct{})
				ready := make(chan struct{}, workers)
				fail := make(chan error, workers)
				rt := make([][each]int64, workers)
				for w := range jobs {
					wg.Add(1)
					go func(w int) {
						defer wg.Done()
						ready <- struct{}{}
						<-start
						for i, q := range jobs[w] {
							now := time.Now()
							res, e := srv.Client().Do(q.r)
							if e != nil {
								fail <- e
								return
							}
							b, e := io.ReadAll(res.Body)
							res.Body.Close()
							if e != nil || res.StatusCode != 206 || res.Header.Get("Content-Range") != q.lenHeader || len(b) != q.n || sha256.Sum256(b) != q.sum {
								fail <- fmt.Errorf("bad signed range w=%d i=%d status=%d err=%v", w, i, res.StatusCode, e)
								return
							}
							rt[w][i] = time.Since(now).Nanoseconds()
						}
					}(w)
				}
				for range workers {
					<-ready
				}
				now, cpu := time.Now(), ma979CPU()
				close(start)
				wg.Wait()
				wall, cost := time.Since(now).Nanoseconds(), ma979CPU()-cpu
				runtime.ReadMemStats(&z)
				close(fail)
				for e := range fail {
					if e != nil {
						t.Fatal(e)
					}
				}
				if s.rep.rangeReads.Load()-n0 != int64(workers*each) {
					t.Fatal("native SQLite route not selected")
				}
				var short, wide []int64
				for w, ws := range jobs {
					for i, q := range ws {
						if q.n == 4096 {
							short = append(short, rt[w][i])
						} else {
							wide = append(wide, rt[w][i])
						}
					}
				}
				q95 := func(v []int64) int64 {
					sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
					return v[(len(v)*95-1)/100]
				}
				t.Logf("MA979 workers=%d round=%d arm=%d short=%d wide=%d short95=%d wide95=%d wall=%d cpu=%d B=%d N=%d", workers, round, arm, len(short), len(wide), q95(short), q95(wide), wall, cost, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
	}
	ma979Mode.Store(0)
}
