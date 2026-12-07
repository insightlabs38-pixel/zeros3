package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA297SignedMultiPage(t *testing.T) {
	if testing.Short() {
		t.Skip("timing only")
	}
	for _, pages := range []int{12, 64} {
		const width = 1000
		bodies := make([][]byte, pages)
		for p := range pages {
			v := listBucketResult{IsTruncated: p+1 != pages}
			if v.IsTruncated {
				v.NextContinuationToken = strconv.Itoa(p + 1)
			}
			for j := range width {
				x := xmlContent{Key: fmt.Sprintf("test/%04d/entry-%03d", p, j), Size: int64(p*width + j + 1), LastModified: "2024-01-01T00:00:00Z"}
				if j == 0 {
					x.LastModified = "unknown instant"
				}
				v.Contents = append(v.Contents, x)
			}
			data, e := xml.Marshal(v)
			if e != nil {
				t.Fatal(e)
			}
			bodies[p] = data
		}
		var calls atomic.Int64
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.Header.Get("Authorization") == "" || r.URL.Query().Get("prefix") != "test/" {
				w.WriteHeader(400)
				return
			}
			p := 0
			if q := r.URL.Query().Get("continuation-token"); q != "" {
				n, e := strconv.Atoi(q)
				if e != nil {
					w.WriteHeader(400)
					return
				}
				p = n
			}
			if p < 0 || p >= pages {
				w.WriteHeader(400)
				return
			}
			calls.Add(1)
			w.Write(bodies[p])
		}))
		rs := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "test", StoreID: "test", Region: "us-east-1"})
		rs.creds = Credentials{AccessKeyID: "MA296LOCAL", SecretAccessKey: "ma296-local-only"}
		ctx := context.Background()
		var want int64
		for p := range pages {
			for j := 1; j < width; j++ {
				want += int64(p*width + j + 1)
			}
		}
		for r := range 6 {
			for q := range 3 {
				arm := (q + r) % 3
				runtime.GC()
				var a, b, ret runtime.MemStats
				runtime.ReadMemStats(&a)
				calls.Store(0)
				start := time.Now()
				count := 0
				var sum int64
				check := func(o remoteListing) { count++; sum += o.Size }
				var e error
				if arm == 1 {
					e = rs.listEach296(ctx, "", check)
				} else {
					e = rs.ma297StockListEach(ctx, "", check)
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				runtime.GC()
				runtime.ReadMemStats(&ret)
				if e != nil || count != pages*(width-1) || sum != want || calls.Load() != int64(pages) {
					t.Fatal(arm, pages, count, sum, e, calls.Load())
				}
				fmt.Printf("MA297WIRE %d %d %d %d %d %d %d\n", pages, r, arm, count, b.TotalAlloc-a.TotalAlloc, int64(ret.HeapAlloc)-int64(a.HeapAlloc), ns)
			}
		}
		rs.close()
		srv.Close()
	}
}
