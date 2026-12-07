package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type ma295Fault struct{}

func (ma295Fault) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func current295(resp *http.Response, limit int64, p *listBucketResult) error {
	b, e := readPeerBody(resp, limit)
	if e != nil {
		return remoteRetryable{e}
	}
	return xml.Unmarshal(b, p)
}
func page295(t *testing.T, n int, token string) []byte {
	t.Helper()
	list := listBucketResult{Name: "test", Prefix: "test/", MaxKeys: n, KeyCount: n, NextContinuationToken: token, IsTruncated: token != ""}
	for i := range n {
		f := xmlContent{Key: fmt.Sprintf("test/native/%06d/a&b", i), LastModified: "2026-11-05T18:29:11Z", ETag: "holder", Size: int64(i + 55), StorageClass: "STANDARD"}
		list.Contents = append(list.Contents, f)
	}
	b, e := xml.Marshal(list)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestMA295RemoteListDecodeDifferential(t *testing.T) {
	body := page295(t, 7, "next")
	cases := []struct {
		name           string
		data           []byte
		lenHint, limit int64
		fault          bool
	}{
		{"valid", body, -1, 65536, false},
		{"valid exact limit", body, int64(len(body)), int64(len(body)), false},
		{"length too large", body, int64(len(body)), int64(len(body) - 1), false},
		{"chunked too large", body, -1, int64(len(body) - 1), false},
		{"trailing opaque", append(bytes.Clone(body), []byte("  trailing literal and <not-xml>")...), -1, 65536, false},
		{"trailing massive", append(bytes.Clone(body), bytes.Repeat([]byte{'x'}, 32768)...), -1, int64(len(body) + 11), false},
		{"truncated first XML", body[:len(body)/2], -1, 65536, false},
		{"failed body after good XML", body, -1, 65536, true},
		{"invalid root", []byte("<Broken>123</Broken>"), -1, 65536, false},
		{"invalid root then failed read", []byte("<Broken>123</Broken>"), -1, 65536, true},
		{"empty", nil, 0, 65536, false},
	}
	for _, v := range cases {
		factory := func() *http.Response {
			var r io.Reader = bytes.NewReader(v.data)
			if v.fault {
				r = io.MultiReader(r, ma295Fault{})
			}
			return &http.Response{Body: io.NopCloser(r), ContentLength: v.lenHint, StatusCode: 200}
		}
		var a, b listBucketResult
		e, f := current295(factory(), v.limit, &a), decodeRemoteList295(factory(), v.limit, &b)
		var re, rf remoteRetryable
		if fmt.Sprint(e) != fmt.Sprint(f) || errors.As(e, &re) != errors.As(f, &rf) || e == nil && !reflect.DeepEqual(a, b) {
			t.Fatal(v.name, e, f)
		}
	}
	if testing.Short() {
		return
	}
	for _, n := range []int{32, 1000, 4000} {
		b := page295(t, n, "")
		ref := listBucketResult{}
		if e := xml.Unmarshal(b, &ref); e != nil {
			t.Fatal(e)
		}
		for r := range 6 {
			for a := range 3 {
				arm := (r + a) % 3
				fn := current295
				if arm == 1 {
					fn = decodeRemoteList295
				}
				var out listBucketResult
				count := max(5, min(240, 20000/n))
				runtime.GC()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				start := time.Now()
				for range count {
					out = listBucketResult{}
					p := &http.Response{Body: io.NopCloser(bytes.NewReader(b)), ContentLength: int64(len(b)), StatusCode: 200}
					if err := fn(p, 16<<20, &out); err != nil {
						t.Fatal(err)
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&y)
				if !reflect.DeepEqual(ref, out) {
					t.Fatal(n, r, arm)
				}
				fmt.Printf("MA295 %d %d %d %d %d %d %d\n", n, r, arm, count, len(b), y.TotalAlloc-x.TotalAlloc, ns)
			}
		}
	}
}
func TestMA295RemoteListNativePagination(t *testing.T) {
	page1, page2 := page295(t, 7, "Next1"), page295(t, 3, "")
	page2 = bytes.ReplaceAll(page2, []byte("test/native/"), []byte("test/cold/"))
	page2 = bytes.Replace(page2, []byte("2026-11-05T18:29:11Z"), []byte("unknown-age"), 1)
	var first, second atomic.Int64
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") == "" || r.URL.Query().Get("prefix") != "test/" {
			w.WriteHeader(400)
			return
		}
		var p []byte
		switch r.URL.Query().Get("continuation-token") {
		case "":
			p = page1
			if first.Add(1) == 1 {
				w.Header().Set("Content-Length", strconv.Itoa(len(p)))
				w.Write(p[:len(p)/2])
				return
			}
		case "Next1":
			p = page2
			second.Add(1)
		default:
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(p)))
		w.Write(p)
	}))
	defer remote.Close()
	rs := newRemoteStore(remoteConfig{Endpoint: remote.URL, Bucket: "test", StoreID: "test", Region: "us-east-1"})
	defer rs.close()
	rs.creds = Credentials{AccessKeyID: "LOCAL_MA295", SecretAccessKey: "local-ma295-test"}
	objects, e := rs.list(context.Background(), "")
	if e != nil || len(objects) != 9 || first.Load() != 2 || second.Load() != 1 || rs.stats.Retries.Load() != 1 {
		t.Fatal("retry/paging", e, len(objects), first.Load(), second.Load(), rs.stats.Retries.Load())
	}
	if !strings.HasPrefix(objects[0].Key, "native/") || objects[0].Size != 55 || !strings.HasPrefix(objects[8].Key, "cold/") || objects[8].Size != 57 {
		t.Fatal(objects)
	}
}

func TestMA295SignedPageDecodeCost(t *testing.T) {
	if testing.Short() {
		t.Skip("benchmark only")
	}
	ctx := context.Background()
	for _, n := range []int{32, 1000, 4000} {
		body := page295(t, n, "")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.Header.Get("Authorization") == "" {
				w.WriteHeader(400)
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.Write(body)
		}))
		rs := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "test", StoreID: "test", Region: "us-east-1"})
		rs.creds = Credentials{AccessKeyID: "LOCAL_MA295", SecretAccessKey: "local-ma295-test"}
		for r := range 6 {
			for q := range 3 {
				arm := (r + q) % 3
				fn := current295
				if arm == 1 {
					fn = decodeRemoteList295
				}
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				for range 9 {
					var page listBucketResult
					e := rs.do(ctx, "test list", http.MethodGet, srv.URL+"/test?list-type=2", nil, nil, func(resp *http.Response) error { return fn(resp, 16<<20, &page) })
					if e != nil || len(page.Contents) != n {
						t.Fatal(n, arm, e, len(page.Contents))
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("MA295WIRE %d %d %d %d %d\n", n, r, arm, b.TotalAlloc-a.TotalAlloc, ns)
			}
		}
		rs.close()
		srv.Close()
	}
}
