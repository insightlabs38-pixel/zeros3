package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA301NativeMultipartSpanGeometry(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	// All test objects pass the real multipart completion flow.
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
		for shape := 0; shape < 3; shape++ {
			split := aligned
			if shape == 1 {
				split += 1599
			}
			if shape == 2 {
				split = 5 << 20
			}
			key := fmt.Sprintf("f%d-s%d", family, shape)
			id := doCreateMultipartUpload(t, client, net.URL, signer, "b", key)
			a, x, _ := doUploadPart(t, client, net.URL, signer, "b", key, id, 1, whole[:split])
			b, y, _ := doUploadPart(t, client, net.URL, signer, "b", key, id, 2, whole[split:])
			if x != http.StatusOK || y != http.StatusOK {
				t.Fatal("upload", x, y)
			}
			ob := &ma301Trace{}
			ma301Observe.Store(ob)
			rep, status, body := doCompleteMultipartUpload(t, client, net.URL, signer, "b", key, id, []completedPartXML{{PartNumber: 1, ETag: a}, {PartNumber: 2, ETag: b}})
			ma301Observe.Store(nil)
			if status != http.StatusOK || rep.ETag != "\""+manualMultipartETag([][]byte{whole[:split], whole[split:]})+"\"" {
				t.Fatal(status, string(body), rep.ETag)
			}
			got := doSignedRequest(t, client, net.URL, signer, http.MethodGet, "/b/"+key, nil, nil)
			output, e := io.ReadAll(got.Body)
			got.Body.Close()
			if e != nil || got.StatusCode != http.StatusOK || !bytes.Equal(output, whole) {
				t.Fatal("logical output", e, got.StatusCode)
			}
			var sources, native, hit int
			ob.mu.Lock()
			for _, x := range ob.events {
				if x.source {
					sources++
				} else {
					native++
					if x.known {
						hit++
					}
				}
				fmt.Printf("TRACE301 %d %d %t %d %d %t\n", family, shape, x.source, x.off, x.n, x.known)
			}
			ob.mu.Unlock()
			fmt.Printf("MA301 %d %d %d %d %d %d %d\n", family, shape, aligned, split, sources, native, hit)
		}
	}
}
