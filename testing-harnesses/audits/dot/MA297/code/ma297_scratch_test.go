package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func response297(b []byte, r io.Reader) *http.Response {
	if r == nil {
		r = bytes.NewReader(b)
	}
	return &http.Response{Body: io.NopCloser(r), ContentLength: -1, StatusCode: 200}
}
func TestMA297ListScratchAttemptIsolation(t *testing.T) {
	var ws listPageScratch297
	p := page295(t, 16, "keepers")
	success := []byte("<ListBucketResult><Contents><Key>new</Key></Contents><CommonPrefixes><Prefix>root</Prefix></CommonPrefixes></ListBucketResult>")
	poison := []byte("<ListBucketResult><Contents><Key>partial</Key><LastModified>2000</LastModified><ETag>left</ETag><Size>100</Size><StorageClass>OLD</StorageClass></Contents><Contents><Key>stage</Key><Size>invalid</Size></Contents></ListBucketResult>")
	short := append(bytes.Clone(p), []byte("trailing")...)
	var a, b listBucketResult
	for _, data := range [][]byte{p, poison, success, short, success, []byte("<ListBucketResult/>")} {
		old := decodeRemoteList295(response297(data, nil), 1<<20, &a)
		fresh := decodeRemoteListUsing297(response297(data, nil), 1<<20, &b, &ws)
		if fmt.Sprint(old) != fmt.Sprint(fresh) || old == nil && !reflect.DeepEqual(a, b) {
			t.Fatal(old, fresh, a, b)
		}
	}
	var remembered listBucketResult
	if e := decodeRemoteListUsing297(response297(p, nil), 1<<20, &remembered, &ws); e != nil {
		t.Fatal(e)
	}
	key := remembered.Contents[0].Key
	reading := io.MultiReader(bytes.NewReader(poison), ma295Fault{})
	old := decodeRemoteList295(response297(nil, io.MultiReader(bytes.NewReader(poison), ma295Fault{})), 1<<20, &a)
	err := decodeRemoteListUsing297(response297(nil, reading), 1<<20, &b, &ws)
	if fmt.Sprint(old) != fmt.Sprint(err) {
		t.Fatal("retry ordering", old, err)
	}
	if e := decodeRemoteListUsing297(response297(success, nil), 1<<20, &b, &ws); e != nil {
		t.Fatal(e)
	}
	if len(b.Contents) != 1 || b.Contents[0].Key != "new" || b.Contents[0].LastModified != "" || b.Contents[0].ETag != "" || b.Contents[0].Size != 0 || key != "test/native/000000/a&b" {
		t.Fatal(b.Contents, key)
	}
	if b.Name != "" || b.NextContinuationToken != "" || b.IsTruncated || len(b.CommonPrefixes) != 1 {
		t.Fatal("page did not reset", b)
	}
}

func TestMA297NativePageScratchCost(t *testing.T) {
	if testing.Short() {
		t.Skip("parse timing only")
	}
	for _, n := range []int{32, 512, 1000, 4000} {
		body := page295(t, n, "next")
		for r := range 6 {
			for q := range 3 {
				arm := (q + r) % 3
				var ws listPageScratch297
				var state *listPageScratch297
				if arm == 1 {
					state = &ws
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				count := max(10, min(180, 22000/n))
				for range count {
					var page listBucketResult
					if e := decodeRemoteListUsing297(response297(body, nil), 16<<20, &page, state); e != nil || len(page.Contents) != n || page.Contents[n-1].Size != int64(n+54) {
						t.Fatal(n, arm, e, len(page.Contents))
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("MA297 %d %d %d %d %d %d %d\n", n, r, arm, count, cap(ws.contents), b.TotalAlloc-a.TotalAlloc, ns)
			}
		}
	}
}
