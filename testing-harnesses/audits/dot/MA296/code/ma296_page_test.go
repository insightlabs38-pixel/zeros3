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

func TestMA296NoExternalCommitBeforeFinalPage(t *testing.T) {
	var del atomic.Int64
	var failPage atomic.Bool
	failPage.Store(true)
	response := listBucketResult{NextContinuationToken: "later", IsTruncated: true, Contents: []xmlContent{
		{Key: "test/" + remoteRootPrefix + "20000101-000000-aaaaaaaaaaaaaaaa" + remoteRootSuffix, LastModified: "2000-01-01T00:00:00Z", Size: 123},
	}}
	body, e := xml.Marshal(response)
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			del.Add(1)
			w.WriteHeader(204)
			return
		}
		if r.URL.Query().Get("continuation-token") == "later" {
			if failPage.Load() {
				w.WriteHeader(400)
			} else {
				w.Write([]byte("<ListBucketResult></ListBucketResult>"))
			}
			return
		}
		if r.URL.Query().Get("prefix") != "test/"+remoteRootPrefix {
			w.WriteHeader(400)
			return
		}
		w.Write(body)
	}))
	defer srv.Close()
	rs := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "test", StoreID: "test", Region: "us-east-1"})
	defer rs.close()
	rs.creds = Credentials{AccessKeyID: "MA296LOCAL", SecretAccessKey: "ma296-local-only"}
	n, err := collectOrphanRoots(context.Background(), rs, &remoteRegistry{}, time.Hour, true)
	if n != 0 || err == nil || del.Load() != 0 || rs.stats.Lists.Load() != 2 {
		t.Fatal(n, err, del.Load(), rs.stats.Lists.Load())
	}
	failPage.Store(false)
	n, err = collectOrphanRoots(context.Background(), rs, &remoteRegistry{}, time.Hour, false)
	if err != nil || n != 1 || del.Load() != 0 {
		t.Fatal("expected one locally staged orphan", n, err, del.Load())
	}
}

func TestMA296NativeListingRetainedCost(t *testing.T) {
	if testing.Short() {
		t.Skip("timing only")
	}
	for _, pages := range []int{4, 36, 120} {
		const width = 512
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
				var list []remoteListing
				count := 0
				var sum int64
				check := func(o remoteListing) { count++; sum += o.Size }
				var e error
				if arm == 1 {
					e = rs.listEach296(ctx, "", check)
				} else {
					list, e = rs.list(ctx, "")
					for _, o := range list {
						check(o)
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				runtime.GC()
				runtime.ReadMemStats(&ret)
				runtime.KeepAlive(list)
				if e != nil || count != pages*(width-1) || sum != want || calls.Load() != int64(pages) {
					t.Fatal(arm, pages, count, sum, e, calls.Load())
				}
				fmt.Printf("MA296 %d %d %d %d %d %d %d\n", pages, r, arm, count, b.TotalAlloc-a.TotalAlloc, int64(ret.HeapAlloc)-int64(a.HeapAlloc), ns)
			}
		}
		rs.close()
		srv.Close()
	}
}
