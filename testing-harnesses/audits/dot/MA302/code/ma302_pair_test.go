package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA302NativeCompletionPairs(t *testing.T) {
	defer ma302Recent.Store(false)
	srv, signer := newTestServerAndSigner(t)
	net := httptest.NewServer(srv)
	defer net.Close()
	client := net.Client()
	if e := doCreateBucket(t, client, net.URL, signer, "b"); e != nil {
		t.Fatal(e)
	}
	for family := 0; family < 3; family++ {
		var whole []byte
		switch family {
		case 0:
			whole = genRandomBytes(7701, 12<<20)
		case 1:
			whole = bytes.Repeat([]byte("namespace storage archive revision for one logical generation\n"), 250000)
		case 2:
			whole = genRandomBytes(7702, 14<<20)
			for i := 0; i < len(whole); i += 37773 {
				copy(whole[i:], bytes.Repeat([]byte("revision record "), 1000))
			}
		}
		aligned := 0
		for aligned < 5<<20 {
			remain := whole[aligned:]
			aligned += findCDCBoundary(remain[:min(len(remain), cdcMaxChunkSize)], false)
		}
		for shape := 0; shape < 2; shape++ {
			split := aligned + shape*1599
			want := "\"" + manualMultipartETag([][]byte{whole[:split], whole[split:]}) + "\""
			check := func(round, arm int, report bool) {
				t.Helper()
				key := fmt.Sprintf("f%d-s%d-r%d-a%d", family, shape, round, arm)
				id := doCreateMultipartUpload(t, client, net.URL, signer, "b", key)
				a, x, _ := doUploadPart(t, client, net.URL, signer, "b", key, id, 1, whole[:split])
				b, y, _ := doUploadPart(t, client, net.URL, signer, "b", key, id, 2, whole[split:])
				if x != http.StatusOK || y != http.StatusOK {
					t.Fatal(x, y)
				}
				ma302Recent.Store(arm == 1)
				parts := []completedPartXML{{PartNumber: 1, ETag: a}, {PartNumber: 2, ETag: b}}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				rep, status, body := doCompleteMultipartUpload(t, client, net.URL, signer, "b", key, id, parts)
				elapsed := time.Since(at)
				runtime.ReadMemStats(&after)
				if status != http.StatusOK || rep.ETag != want {
					t.Fatal(status, string(body), rep.ETag, want)
				}
				got := doSignedRequest(t, client, net.URL, signer, http.MethodGet, "/b/"+key, nil, nil)
				out, e := io.ReadAll(got.Body)
				got.Body.Close()
				if e != nil || got.StatusCode != http.StatusOK || !bytes.Equal(out, whole) {
					t.Fatal(e, got.StatusCode)
				}
				if report {
					fmt.Printf("MA302 %d %d %d %d %d %d\n", family, shape, round, arm, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
				}
			}
			check(-1, 0, false)
			for round := 0; round < 7; round++ {
				for ix := 0; ix < 3; ix++ {
					check(round, (ix+round)%3, true)
				}
			}
		}
	}
}
