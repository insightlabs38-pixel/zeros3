package main

import (
	"bytes"
	"crypto/md5"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA3218WidePartsReopen(t *testing.T) {
	for _, x := range []struct {
		name      string
		n, stride int
	}{{"dense129", 129, 1}, {"sparse257", 257, 37}} {
		t.Run(x.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			srv, signer := newTestServerAndSignerFor(t, s)
			ts := httptest.NewServer(srv)
			defer ts.Close()
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			c := ts.Client()
			mustOK(t, doCreateBucket(t, c, ts.URL, signer, "b"))
			id := doCreateMultipartUpload(t, c, ts.URL, signer, "b", "k")
			expected := map[int]string{}
			put := func(n int, b []byte) {
				t.Helper()
				got, sc, body := doUploadPart(t, c, ts.URL, signer, "b", "k", id, n, b)
				want := fmt.Sprintf("%x", md5.Sum(b))
				if sc != 200 || got != want {
					t.Fatalf("signed part %d status=%d ETag=%q: %s", n, sc, got, body)
				}
				expected[n] = want
			}
			for i := 0; i < x.n; i++ {
				n := i*x.stride + 1
				put(n, []byte(fmt.Sprintf("first/%d", n)))
			}
			for _, i := range []int{0, 31, 63, x.n - 1} {
				n := i*x.stride + 1
				put(n, []byte(fmt.Sprintf("replacement/%d", n)))
			}
			type query struct{ marker, limit int }
			all := func(store *Store, ts *httptest.Server, sign testSigner) map[query][]byte {
				matches := map[query][]byte{}
				read := func(q query) listPartsResult {
					path := fmt.Sprintf("/b/k?uploadId=%s&part-number-marker=%d&max-parts=%d", id, q.marker, q.limit)
					resp := doSignedRequest(t, ts.Client(), ts.URL, sign, http.MethodGet, path, nil, nil)
					data, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					mustOK(t, e)
					if resp.StatusCode != 200 {
						t.Fatal("signed list", resp.StatusCode, string(data))
					}
					var v listPartsResult
					mustOK(t, xml.Unmarshal(data, &v))
					want, e := store.ma2410StockPage("b", "k", id, q.marker, q.limit)
					mustOK(t, e)
					if v.PartNumberMarker != q.marker || v.MaxParts != q.limit || v.IsTruncated != want.truncated || v.NextPartNumberMarker != want.nextPartNumberMarker || len(v.Part) != len(want.parts) {
						t.Fatal("list shape", q)
					}
					for i, p := range v.Part {
						row := want.parts[i]
						etag := strings.Trim(p.ETag, "\"")
						if p.PartNumber != row.partNumber || p.LastModified != iso8601(row.uploadedAt) || p.Size != row.size || etag != row.etag || etag != expected[p.PartNumber] {
							t.Fatal("part metadata", q, p)
						}
					}
					matches[q] = data
					return v
				}
				seen := map[int]bool{}
				for m := 0; ; {
					page := read(query{m, 11})
					for _, p := range page.Part {
						if seen[p.PartNumber] {
							t.Fatal("repeat page row")
						}
						seen[p.PartNumber] = true
					}
					if !page.IsTruncated {
						break
					}
					if page.NextPartNumberMarker <= m {
						t.Fatal("non-progress")
					}
					m = page.NextPartNumberMarker
				}
				if len(seen) != x.n {
					t.Fatal("incomplete signed traversal", len(seen), x.n)
				}
				for _, m := range []int{0, 1, 63, 127, 129, 5000, 9999, 10000} {
					for _, p := range []int{1, 32, 1000} {
						read(query{m, p})
					}
				}
				return matches
			}
			before := all(s, ts, signer)
			ts.Close()
			mustOK(t, s.Close())
			s = nil
			reopened, e := OpenStore(dir)
			mustOK(t, e)
			defer reopened.Close()
			srv, signer = newTestServerAndSignerFor(t, reopened)
			ts2 := httptest.NewServer(srv)
			defer ts2.Close()
			after := all(reopened, ts2, signer)
			if len(before) != len(after) {
				t.Fatal("request set changed")
			}
			for q, want := range before {
				if !bytes.Equal(after[q], want) {
					t.Fatal("signed bytes changed", q)
				}
			}
			t.Logf("MA3218 exact wide reopen parts=%d signed_pages_each_epoch=%d", x.n, len(after))
		})
	}
}
