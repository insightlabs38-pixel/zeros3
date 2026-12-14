package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestMA3235PartitionControls(t *testing.T) {
	for _, mode := range []string{"ascending", "reverse", "same-key", "equals", "modulo"} {
		var rows []*multipartUpload
		for j := 0; j < 65_536; j++ {
			k := j
			if mode == "reverse" {
				k = 65_536 - j
			}
			if mode == "same-key" {
				k = 0
			}
			if mode == "modulo" {
				k = j % 431
			}
			id := fmt.Sprint(j)
			if mode == "equals" {
				k, id = 0, "x"
			}
			rows = append(rows, &multipartUpload{key: fmt.Sprintf("K-%08d", k), uploadID: id})
		}
		want := slices.Clone(rows)
		slices.SortFunc(want, ma3235Compare)
		for _, n := range []int{0, 1, 32, 1001, 8192, len(rows) / 2, len(rows)} {
			got := ma3235Take(slices.Clone(rows), n)
			slices.SortFunc(got, ma3235Compare)
			if !slices.EqualFunc(got, want[:n], func(a, b *multipartUpload) bool { return ma3235Compare(a, b) == 0 }) {
				t.Fatal("order statistic mismatch", mode, n)
			}
		}
	}
}
func TestMA3235SignedFirstPageExact(t *testing.T) {
	defer ma3235Fast.Store(false)
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	mustOK(t, doCreateBucket(t, client, ts.URL, signer, "b"))
	_ = doCreateMultipartUpload(t, client, ts.URL, signer, "b", "actual-seed")
	s := srv.store
	s.mu.Lock()
	for i := range 65_536 {
		id := fmt.Sprintf("id-%08d", i)
		s.uploads[id] = &multipartUpload{bucket: "b", uploadID: id, key: fmt.Sprintf("猫/test/%04d", i%4096)}
	}
	s.mu.Unlock()
	read := func(q string) []byte {
		r := doSignedRequest(t, client, ts.URL, signer, http.MethodGet, "/b?uploads&"+q, nil, nil)
		p, e := io.ReadAll(r.Body)
		r.Body.Close()
		mustOK(t, e)
		if r.StatusCode != 200 {
			t.Fatalf("signed page %d %s", r.StatusCode, p)
		}
		return p
	}
	for _, q := range []string{"max-uploads=1", "max-uploads=32", "max-uploads=1000", "max-uploads=1000&key-marker=no", "max-uploads=3&delimiter=%2F", "max-uploads=30&prefix=xyz"} {
		ma3235Fast.Store(false)
		want := read(q)
		ma3235Fast.Store(true)
		for i := 0; i < 4; i++ {
			if !bytes.Equal(want, read(q)) {
				t.Fatal("signed bytes differ", q)
			}
		}
	}
}

var ma3235Sink listMultipartUploadsPage

func BenchmarkMA3235FirstPage(b *testing.B) {
	for _, count := range []int{4096, 16384, 65536} {
		s := &Store{buckets: map[string]*bucketEntry{"b": {}}, uploads: make(map[string]*multipartUpload, count)}
		for i := 0; i < count; i++ {
			id := fmt.Sprintf("id-%08d", i)
			s.uploads[id] = &multipartUpload{bucket: "b", uploadID: id, key: fmt.Sprintf("key/%08d", i/4)}
		}
		for _, cap := range []int{32, 1000} {
			for arm := range 3 {
				mode := arm == 1
				b.Run(fmt.Sprintf("%d/%d/arm%d", count, cap, arm), func(b *testing.B) {
					ma3235Fast.Store(mode)
					b.Cleanup(func() { ma3235Fast.Store(false) })
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						var e error
						ma3235Sink, e = s.ListMultipartUploads("b", "", "", "", "", cap)
						if e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
