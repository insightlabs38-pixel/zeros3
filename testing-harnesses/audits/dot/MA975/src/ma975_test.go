package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma975Mode atomic.Int64

func ma975CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA975SQLiteSigned(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "distinct controlled SQLite fixture route for native signed measurements")
	for _, ps := range []int{1024, 4096} {
		t.Run(fmt.Sprint(ps), func(t *testing.T) {
			data, e := os.ReadFile(fmt.Sprintf("../../ma974/data/audit-%d.db", ps))
			mustOK(t, e)
			s := repOpenStore(t, repModePrefer)
			_, e = s.PutObject("b", "sqlite", data, "application/x-sqlite3", nil)
			mustOK(t, e)
			ent, m := repManifestOf(t, s, "b", "sqlite")
			if !repHasRoot(s, ent.manifestUUID) {
				t.Fatal("native SQLite fixture missing")
			}
			r, e := s.repOpenReader(m, byteRange{0, int64(len(data) - 1)})
			mustOK(t, e)
			if r == nil || !bytes.Equal(repCollectReader(t, r), data) {
				t.Fatal("whole proof differs")
			}
			cr := Credentials{AccessKeyID: "MA975_LOCAL", SecretAccessKey: "local-fixture-only"}
			sign := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, cr, "us-east-1"))
			defer server.Close()
			read := func(off, n int) {
				headers := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)}
				res := doSignedRequest(t, server.Client(), server.URL, sign, http.MethodGet, "/b/sqlite", nil, headers)
				got, e := io.ReadAll(res.Body)
				res.Body.Close()
				mustOK(t, e)
				if res.StatusCode != 206 || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(data)) || !bytes.Equal(got, data[off:off+n]) {
					t.Fatal("incorrect signed SQLite route", off, n, res.StatusCode)
				}
			}
			for round := range 5 {
				for j := range 3 {
					arm := (round + j) % 3
					ma975Mode.Store(int64(arm))
					for _, lane := range []struct {
						name   string
						off, n int
					}{
						{"header-100", 0, 100}, {"node-cross", ps*64 - 9, 319},
						{"sparse-4k", ps*31 + 79, 4096}, {"short-16k", ps*65 + 20, 16 << 10},
						{"wide-64k-control", ps*59 + 23, 64 << 10}, {"mixed-control", ps*17 + 8, 257},
					} {
						runtime.GC()
						before := s.rep.rangeReads.Load()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						const count = 12
						times := [count]int64{}
						started, c := time.Now(), ma975CPU()
						for ix := range count {
							off, n := lane.off, lane.n
							if lane.name == "sparse-4k" {
								off += ps * 7 * ix
							}
							if lane.name == "mixed-control" && ix%3 == 2 {
								off, n = ps*49+13, 64<<10
							}
							each := time.Now()
							read(off, n)
							times[ix] = time.Since(each).Nanoseconds()
						}
						wall, cpu := time.Since(started).Nanoseconds(), ma975CPU()-c
						runtime.ReadMemStats(&z)
						if s.rep.rangeReads.Load()-before != count {
							t.Fatal("native range fixture not selected", ps, arm, lane.name)
						}
						sort.Slice(times[:], func(i, j int) bool { return times[i] < times[j] })
						t.Logf("MA975 ps=%d arm=%d round=%d lane=%s wall=%d cpu=%d p95=%d B=%d N=%d", ps, arm, round, lane.name, wall, cpu, times[(count*95-1)/100], z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma975Mode.Store(0)
}
