package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestMA3588PriceAndOwnership(t *testing.T) {
	defer ma3588Mode.Store(0)
	for _, shape := range []string{"dense", "unique", "flat", "late"} {
		t.Run(shape, func(t *testing.T) {
			s := &Store{buckets: map[string]*bucketEntry{"b": nil}, uploads: map[string]*multipartUpload{}}
			const p = "prefix/é/"
			delim, marker := "--", ""
			if shape == "flat" {
				delim = ""
			}
			if shape == "late" {
				marker = p + "00005--"
			}
			for i := 0; i < 16384; i++ {
				id := fmt.Sprintf("I%05d", i)
				group := i % 8
				if shape == "unique" {
					group = i
				}
				key := fmt.Sprintf("%s%05d--%05d-%s", p, group, i, strings.Repeat("字", 190))
				s.uploads[id] = &multipartUpload{bucket: "b", key: key, uploadID: id}
			}
			list := func() listMultipartUploadsPage {
				r, e := s.ListMultipartUploads("b", p, delim, marker, "", 64)
				mustOK(t, e)
				return r
			}
			ma3588Mode.Store(0)
			want := list()
			if shape == "dense" {
				alias := func(page listMultipartUploadsPage) bool {
					backings := map[*byte]bool{}
					for _, v := range s.uploads {
						backings[unsafe.StringData(v.key)] = true
					}
					for _, cp := range page.commonPrefixes {
						if backings[unsafe.StringData(cp)] {
							return true
						}
					}
					return false
				}
				ma3588Mode.Store(1)
				if !alias(list()) {
					t.Fatal("substring negative control should share full key backing")
				}
				ma3588Mode.Store(2)
				if alias(list()) {
					t.Fatal("emitted prefix retained full key backing")
				}
			}
			rounds, n := 5, 5
			if os.Getenv("MA3588_RACE") == "1" {
				rounds, n = 1, 2
			}
			for r := 0; r < rounds; r++ {
				seq := []int{0, 1, 2, 3}
				if r%2 != 0 {
					seq = []int{3, 2, 1, 0}
				}
				for _, m := range seq {
					ma3588Mode.Store(uint32(m % 3))
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					t0 := time.Now()
					var got listMultipartUploadsPage
					for k := 0; k < n; k++ {
						got = list()
					}
					ns := time.Since(t0).Nanoseconds()
					runtime.ReadMemStats(&after)
					if !reflect.DeepEqual(want, got) {
						t.Fatal("grouping or continuation differs")
					}
					t.Logf("MA3588 price shape=%s r=%d mode=%d ns=%d alloc=%d n=%d", shape, r, m, ns, after.TotalAlloc-before.TotalAlloc, n)
				}
			}
		})
	}
	t.Log("MA3588 exact: detached emitted prefixes and alternate raw alias confirmed")
}
func TestMA3588Signed(t *testing.T) {
	useProductionLayout(t)
	defer ma3588Mode.Store(0)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	const p = "préf/"
	for i := 0; i < 1500; i++ {
		key := fmt.Sprintf("%sg%d%%--姉%04d%s", p, i%9, i, strings.Repeat("v", 600))
		if i%159 == 0 {
			key = fmt.Sprintf("%sz%04d", p, i)
		}
		_, e := s.createMultipartUpload("b", key, "application/octet-stream", nil, time.Unix(1760000000, 0).UTC())
		mustOK(t, e)
	}
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	exact := 0
	for _, delim := range []string{"--", ""} {
		for _, marker := range []string{"", p + "g4%--", p + "g7%--姉01", p + "z0000"} {
			for _, cap := range []string{"1", "4", "1000"} {
				q := url.Values{"uploads": {""}, "prefix": {p}, "delimiter": {delim}, "max-uploads": {cap}, "key-marker": {marker}, "encoding-type": {"url"}}
				var want []byte
				for m := uint32(0); m <= 2; m++ {
					ma3588Mode.Store(m)
					resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b?"+q.Encode(), nil, nil)
					b, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					mustOK(t, e)
					if resp.StatusCode != 200 {
						t.Fatalf("signed page response %d: %s", resp.StatusCode, b)
					}
					if m == 0 {
						want = b
					} else {
						if !bytes.Equal(want, b) {
							t.Fatalf("signed page changed: %v", q)
						}
						exact++
					}
				}
			}
		}
	}
	t.Logf("MA3588 exact: %d signed URL-encoding and grouped cursor comparisons", exact)
}
