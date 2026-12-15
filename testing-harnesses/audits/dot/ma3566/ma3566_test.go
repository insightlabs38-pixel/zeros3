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
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3566Methods(t *testing.T) {
	defer func() { ma3566CompactEnabled.Store(false) }()
	for _, shape := range []string{"dense4", "dense128", "mostly-unique", "flat", "non-delimited", "late-dense"} {
		t.Run(shape, func(t *testing.T) {
			s := &Store{buckets: map[string]*bucketEntry{}, uploads: map[string]*multipartUpload{}}
			s.buckets["b"] = nil
			for i := 0; i < 16384; i++ {
				id := fmt.Sprintf("I%05d", i)
				g := i
				switch shape {
				case "dense4", "late-dense":
					g = i % 4
				case "dense128":
					g = i % 128
				case "mostly-unique":
					if i%3 == 0 {
						g = 0
					}
				}
				key := fmt.Sprintf("root/%05d--%03d", g, i%257)
				if i%129 == 0 || shape == "flat" {
					key = fmt.Sprintf("root/z%05d", i)
				}
				s.uploads[id] = &multipartUpload{bucket: "b", key: key, uploadID: id}
			}
			delim, marker := "--", ""
			if shape == "non-delimited" {
				delim = ""
			}
			if shape == "late-dense" {
				marker = "root/00002--"
			}
			list := func() listMultipartUploadsPage {
				v, e := s.ListMultipartUploads("b", "root/", delim, marker, "", 64)
				mustOK(t, e)
				return v
			}
			reps, pairs := 5, 5
			if os.Getenv("MA3566_RACE") == "1" {
				reps, pairs = 2, 1
			}
			ma3566CompactEnabled.Store(false)
			expected := list()
			for r := 0; r < pairs; r++ {
				seq := []int{0, 1, 2}
				if r%2 != 0 {
					seq = []int{2, 1, 0}
				}
				for _, m := range seq {
					runtime.GC()
					var before, after runtime.MemStats
					ma3566CompactEnabled.Store(m == 1)
					runtime.ReadMemStats(&before)
					var got listMultipartUploadsPage
					start := time.Now()
					for k := 0; k < reps; k++ {
						got = list()
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					if !reflect.DeepEqual(got, expected) {
						t.Fatalf("%s mode %d changes exact cursor or items", shape, m)
					}
					t.Logf("MA3566 price shape=%s r=%d mode=%d ns=%d alloc=%d reps=%d", shape, r, m, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, reps)
				}
			}
		})
	}
	t.Log("MA3566 exact: current methods preserve items and raw marker in six roster shapes")
}

func TestMA3566SignedPages(t *testing.T) {
	useProductionLayout(t)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer func() { mustOK(t, s.Close()) }()
	defer func() { ma3566CompactEnabled.Store(false) }()
	mustOK(t, s.CreateBucket("b"))
	at := time.Unix(1760000000, 0).UTC()
	for i := 0; i < 2180; i++ {
		key := fmt.Sprintf("prefix/%c--%s%03d-late", 'a'+rune(i%4), []string{"ß", "心", "🦦", "é"}[(i/4)%4], i%125)
		if i%185 == 0 {
			key = fmt.Sprintf("prefix/z%d", i)
		}
		_, e := s.createMultipartUpload("b", key, "application/octet-stream", nil, at)
		mustOK(t, e)
	}
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	fetch := func(p url.Values, compact bool) []byte {
		ma3566CompactEnabled.Store(compact)
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b?"+p.Encode(), nil, nil)
		defer resp.Body.Close()
		v, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected LIST response %d: %s", resp.StatusCode, v)
		}
		return v
	}
	type cursor struct {
		Key  string `xml:"NextKeyMarker"`
		ID   string `xml:"NextUploadIdMarker"`
		More bool   `xml:"IsTruncated"`
	}
	exact := 0
	for _, seed := range []string{"", "prefix/a--", "prefix/a--ß002-late", "prefix/c--", "prefix/z0"} {
		q := url.Values{"uploads": {""}, "prefix": {"prefix/"}, "delimiter": {"--"}, "max-uploads": {"1"}, "key-marker": {seed}}
		for i := 0; i < 7; i++ {
			stock, alt := fetch(q, false), fetch(q, true)
			if !bytes.Equal(stock, alt) {
				t.Fatalf("seed=%s page=%d differs", seed, i)
			}
			exact++
			var c cursor
			mustOK(t, xml.Unmarshal(stock, &c))
			if !c.More {
				break
			}
			if c.Key == "" || c.ID == "" {
				t.Fatalf("missing emitted cursor: %s", stock)
			}
			q.Set("key-marker", c.Key)
			q.Set("upload-id-marker", c.ID)
		}
	}
	if exact < 20 {
		t.Fatalf("only %d signed pairs", exact)
	}
	t.Logf("MA3566 exact: %d signed unicode delimiter and continuation page pairs", exact)
}
