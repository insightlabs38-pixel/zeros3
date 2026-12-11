package main

import (
	"archive/tar"
	"compress/gzip"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA1383ReleasePaths(t *testing.T) {
	dir := os.Getenv("MA1383_RELEASES")
	if dir == "" {
		t.Skip("set MA1383_RELEASES to the directory of pinned release tarballs")
	}
	g1CDCSpecific(t, "layout")
	for _, asset := range []string{"curl-8.14.1", "nginx-1.28.0"} {
		t.Run(asset, func(t *testing.T) {
			f, e := os.Open(filepath.Join(dir, asset+".tar.gz"))
			mustOK(t, e)
			defer f.Close()
			gz, e := gzip.NewReader(f)
			mustOK(t, e)
			defer gz.Close()
			tr := tar.NewReader(gz)
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			keys := []string{}
			for {
				h, e := tr.Next()
				if e == io.EOF {
					break
				}
				mustOK(t, e)
				if h.Typeflag != tar.TypeReg {
					continue
				}
				k := strings.TrimPrefix(h.Name, asset+"/")
				if k == h.Name || k == "" {
					t.Fatal("unexpected release path", h.Name)
				}
				_, e = s.PutObject("b", k, []byte("same payload; distinct release paths"), "text/plain", nil)
				mustOK(t, e)
				keys = append(keys, k)
			}
			if len(keys) < 100 {
				t.Fatal("unexpectedly small release", asset)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			for i, k := range keys {
				if i%61 == 0 {
					mustOK(t, s.DeleteObject("b", k))
				}
			}
			for _, k := range []string{"~new/なまえ source", "~new/escaped+name"} {
				_, e = s.PutObject("b", k, []byte("overlay"), "text/plain", nil)
				mustOK(t, e)
			}
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("overlay verify")
			}
			distinctPages := 0
			for _, p := range []string{"", "src/", "docs/", "~new/"} {
				for _, del := range []string{"", "/"} {
					for _, limit := range []int{1, 31, 1000} {
						cursor := ""
						for range 8 {
							old, e := s.listMA1383Baseline("b", p, del, cursor, limit)
							mustOK(t, e)
							got, e := s.ListObjectsV2("b", p, del, cursor, limit)
							mustOK(t, e)
							if !reflect.DeepEqual(old, got) {
								t.Fatal("result changed", p, del, cursor, limit)
							}
							distinctPages++
							if !got.truncated {
								break
							}
							if got.lastConsumedKey <= cursor {
								t.Fatal("cursor did not progress")
							}
							cursor = got.lastConsumedKey
						}
					}
				}
			}
			creds := Credentials{AccessKeyID: "AKIAMA1383LOCAL001", SecretAccessKey: "MA1383FixtureOnlyNeverReal0000000"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer server.Close()
			cursor := ""
			signed := 0
			for range 7 {
				old, e := s.listMA1383Baseline("b", "", "/", cursor, 31)
				mustOK(t, e)
				q := "/b?list-type=2&delimiter=%2F&max-keys=31"
				if cursor != "" {
					q += "&continuation-token=" + encodeContinuationToken(cursor)
				}
				r := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, q, nil, nil)
				body, e := io.ReadAll(r.Body)
				mustOK(t, e)
				mustOK(t, r.Body.Close())
				if r.StatusCode != 200 {
					t.Fatal("signed LIST", r.StatusCode)
				}
				var out struct {
					Contents              []struct{ Key string }
					CommonPrefixes        []struct{ Prefix string }
					IsTruncated           bool
					NextContinuationToken string
				}
				mustOK(t, xml.Unmarshal(body, &out))
				if len(out.Contents) != len(old.contents) || len(out.CommonPrefixes) != len(old.commonPrefixes) || out.IsTruncated != old.truncated {
					t.Fatal("signed page shape mismatch")
				}
				for i, k := range out.Contents {
					if k.Key != old.contents[i].key {
						t.Fatal("signed key differs")
					}
				}
				for i, k := range out.CommonPrefixes {
					if k.Prefix != old.commonPrefixes[i] {
						t.Fatal("signed prefix differs")
					}
				}
				signed++
				if !out.IsTruncated {
					break
				}
				next, e := decodeContinuationToken(out.NextContinuationToken)
				mustOK(t, e)
				if next != old.lastConsumedKey {
					t.Fatal("signed cursor differs")
				}
				cursor = next
			}
			t.Logf("MA1383 asset=%s files=%d exact_pages=%d signed=%d", asset, len(keys), distinctPages, signed)
			if os.Getenv("MA1383_MEASURE") == "" {
				return
			}
			for _, q := range []struct{ p, d string }{{"", "/"}, {"", ""}, {"docs/", "/"}} {
				refs := []func(string, string, string, string, int) (listObjectsV2Page, error){s.listMA1383Baseline, s.ListObjectsV2}
				for pair := range 7 {
					for slot := range 2 {
						mode := (pair + slot) % 2
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						t0 := time.Now()
						for range 96 {
							_, e = refs[mode]("b", q.p, q.d, "", 1000)
							mustOK(t, e)
						}
						dt := time.Since(t0)
						runtime.ReadMemStats(&b)
						t.Logf("MA1383-read asset=%s query=%q mode=%d pair=%d ns=%d alloc=%d", asset, path.Join(q.p, q.d), mode, pair, dt.Nanoseconds()/96, (b.TotalAlloc-a.TotalAlloc)/96)
					}
				}
			}
		})
	}
}
