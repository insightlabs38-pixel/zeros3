package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func ma3128P95(a []int64) int64 {
	slices.Sort(a)
	return a[(len(a)*95-1)/100]
}

func TestMA3128PointContention(t *testing.T) {
	defer ma3110Pinned.Store(false)
	exactRead, exactWrite := 0, 0
	for _, cap := range []string{"32", "0"} {
		for _, width := range []int{16, 768} {
			t.Run(fmt.Sprintf("cache=%s/history=%d", cap, width), func(t *testing.T) {
				t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", cap)
				s, ts, sign := z209Server(t, "us-east-1")
				mustOK(t, s.CreateBucket("bkt"))
				key := "archive/client/key"
				for i := 0; i <= width; i++ {
					_, e := s.PutObject("bkt", key, b4Body(3128+i, 510+i%35), "application/octet-stream", nil)
					mustOK(t, e)
				}
				mustOK(t, s.nsConsolidate(true))
				rows, _, e := s.ListVersions("bkt", key)
				mustOK(t, e)
				paths, want := make([]string, 4), make([]string, 4)
				ma3110Pinned.Store(false)
				for j, n := range []int{0, width / 2, width - 1} {
					paths[j] = zeros3SyncObjectPath + "?" + url.Values{"bucket": {"bkt"}, "key": {key}, "retained-version": {rows[n].versionID}}.Encode()
					status, body := z209Do(t, ts, sign, http.MethodGet, paths[j], nil)
					if status != http.StatusOK {
						t.Fatal("archive read setup failed", status)
					}
					want[j] = body
				}
				paths[3] = zeros3SyncObjectPath + "?" + url.Values{"bucket": {"bkt"}, "key": {key}, "retained-version": {"not-found"}}.Encode()
				status, missing := z209Do(t, ts, sign, http.MethodGet, paths[3], nil)
				if status != 404 {
					t.Fatal("missing version did not return 404", status)
				}
				want[3] = missing
				codes := [4]int{200, 200, 200, 404}
				writeBody := b4Body(3128, 640)
				for rep, order := range [4][3]int{{0, 1, 2}, {2, 0, 1}, {1, 2, 0}, {2, 1, 0}} {
					for _, arm := range order {
						ma3110Pinned.Store(arm == 1)
						const readers, reads, writes = 4, 24, 21
						var latency [readers][reads]int64
						var w []int64
						start := make(chan struct{})
						var wg sync.WaitGroup
						for id := 0; id < readers; id++ {
							wg.Go(func() {
								<-start
								for i := 0; i < reads; i++ {
									j := (id + i) % len(paths)
									tm := time.Now()
									code, body := z209Do(t, ts, sign, http.MethodGet, paths[j], nil)
									latency[id][i] = time.Since(tm).Nanoseconds()
									if code != codes[j] || body != want[j] {
										t.Error("signed archived description changed", code)
									}
								}
							})
						}
						runtime.GC()
						close(start)
						var consolidate chan error
						for j := 0; j < writes; j++ {
							if j == 7 {
								consolidate = make(chan error, 1)
								go func() { consolidate <- s.nsConsolidate(true) }()
							}
							path := fmt.Sprintf("/bkt/write-%d-%d-%d", rep, arm, j)
							tm := time.Now()
							code, _ := z209Do(t, ts, sign, http.MethodPut, path, writeBody)
							w = append(w, time.Since(tm).Nanoseconds())
							if code != 200 {
								t.Fatal("ordinary write failed", code)
							}
						}
						mustOK(t, <-consolidate)
						wg.Wait()
						exactRead += readers * reads
						exactWrite += writes
						var rx []int64
						for _, a := range latency {
							rx = append(rx, a[:]...)
						}
						t.Logf("MA3128_PAIR cache=%s width=%d rep=%d arm=%d read_p95=%d write_p95=%d", cap, width, rep, arm, ma3128P95(rx), ma3128P95(w))
					}
				}
				mustOK(t, s.Close())
				re, e := OpenStore(s.root)
				mustOK(t, e)
				defer re.Close()
				_, b, e := re.GetObject("bkt", "write-3-0-20")
				mustOK(t, e)
				if !bytes.Equal(b, writeBody) {
					t.Fatal("ordinary writer bytes did not survive reopen")
				}
				h, _, e := re.ListVersions("bkt", key)
				mustOK(t, e)
				if len(h) != width || h[0].versionID != rows[0].versionID {
					t.Fatal("archive history changed after contention")
				}
			})
		}
	}
	t.Logf("MA3128 exact signed archived lookups=%d ordinary writes=%d", exactRead, exactWrite)
}
