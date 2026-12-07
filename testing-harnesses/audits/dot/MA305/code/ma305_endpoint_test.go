package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA305NativeListTiming(t *testing.T) {
	defer ma305StockListXML.Store(false)
	srv, signer := newTestServerAndSigner(t)
	net := httptest.NewServer(srv)
	defer net.Close()
	cl := net.Client()
	if e := doCreateBucket(t, cl, net.URL, signer, "b"); e != nil {
		t.Fatal(e)
	}
	var keys []string
	for i := 0; i < 1031; i++ {
		// Three real key shapes and identical bytes permit genuine manifest
		// visits without filling the disk with unrelated CAS payload.
		key := fmt.Sprintf("wide/f%04d", i)
		if i%9 == 0 {
			key = fmt.Sprintf("wide/d%04d/a b<&梟", i)
		}
		if i%7 == 0 {
			key = fmt.Sprintf("wide/q%04d/🪺 file", i)
		}
		keys = append(keys, key)
		path := (&url.URL{Path: "/b/" + key}).EscapedPath()
		resp := doSignedRequest(t, cl, net.URL, signer, http.MethodPut, path, []byte("same payload"), nil)
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatal("put", i, resp.StatusCode)
		}
	}
	pub := srv.store
	prime := func() {
		t.Helper()
		for _, key := range keys {
			if _, _, e := pub.headServed("b", key); e != nil {
				t.Fatal(e)
			}
		}
	}
	req := func(path string) ([]byte, int) {
		t.Helper()
		resp := doSignedRequest(t, cl, net.URL, signer, http.MethodGet, path, nil, nil)
		data, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		if e != nil {
			t.Fatal(e)
		}
		return data, resp.StatusCode
	}
	for i, q := range []string{
		"prefix=nomatch&max-keys=1000",
		"prefix=wide%2F&max-keys=128",
		"prefix=wide%2F&max-keys=1000",
		"prefix=wide%2F&max-keys=1000&encoding-type=url&delimiter=%2F",
	} {
		path := "/b?list-type=2&" + q
		ma305StockListXML.Store(true)
		want, status := req(path)
		var parsed listBucketResult
		if e := xml.Unmarshal(want, &parsed); e != nil || status != 200 {
			t.Fatal(i, status, e)
		}
		if parsed.KeyCount != []int{0, 128, 1000, 1000}[i] {
			t.Fatal(i, parsed.KeyCount)
		}
		for regime := 0; regime < 2; regime++ {
			if regime == 1 && i == 0 {
				continue
			}
			if regime == 0 {
				prime()
			}
			k := 11
			if regime == 1 {
				k = 4
			}
			for round := 0; round < 7; round++ {
				for j := 0; j < 3; j++ {
					arm := (j + round) % 3
					ma305StockListXML.Store(arm != 1)
					for it := 0; it < k; it++ {
						if regime == 1 {
							pub.mcache.purge()
						}
						var b, a runtime.MemStats
						runtime.ReadMemStats(&b)
						at := time.Now()
						got, status := req(path)
						elapsed := time.Since(at)
						runtime.ReadMemStats(&a)
						if status != 200 || !bytes.Equal(got, want) {
							t.Fatal(i, regime, round, arm, status, len(got), len(want))
						}
						fmt.Printf("MA305 %d %d %d %d %d %d %d %d\n", i, regime, round, arm, it, elapsed.Nanoseconds(), a.TotalAlloc-b.TotalAlloc, len(got))
					}
				}
			}
		}
	}
}

func TestMA305NativeListLateFailure(t *testing.T) {
	originalSegments := smallObjectSegments
	smallObjectSegments = false // the fault fixture requires loose manifests
	t.Cleanup(func() { smallObjectSegments = originalSegments })
	defer ma305StockListXML.Store(false)
	srv, signer := newTestServerAndSigner(t)
	net := httptest.NewServer(srv)
	defer net.Close()
	c := net.Client()
	if e := doCreateBucket(t, c, net.URL, signer, "b"); e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"a", "m", "z"} {
		r := doSignedRequest(t, c, net.URL, signer, http.MethodPut, "/b/"+k, []byte("same"), nil)
		r.Body.Close()
		if r.StatusCode != 200 {
			t.Fatal(r.StatusCode)
		}
	}
	for _, k := range []string{"a", "m", "z"} {
		srv.store.mcache.purge()
		v, e := srv.store.lookupObject("b", k)
		if e != nil {
			t.Fatal(e)
		}
		p := filepath.Join(srv.store.root, "manifests", v.manifestUUID+".json")
		if e = os.Rename(p, p+".fixture"); e != nil {
			t.Fatal(e)
		}
		var want []byte
		for _, stock := range []bool{true, false} {
			ma305StockListXML.Store(stock)
			r := doSignedRequest(t, c, net.URL, signer, http.MethodGet, "/b?list-type=2", nil, nil)
			b, e := io.ReadAll(r.Body)
			r.Body.Close()
			if r.StatusCode != 500 || e != nil || bytes.Contains(b, []byte("<ListBucketResult>")) || !bytes.Contains(b, []byte("<Code>InternalError</Code>")) {
				t.Fatal(k, stock, r.StatusCode, e, string(b))
			}
			if stock {
				want = b
			} else if !bytes.Equal(want, b) {
				t.Fatal(k, "different error responses")
			}
		}
		if e = os.Rename(p+".fixture", p); e != nil {
			t.Fatal(e)
		}
	}
}
