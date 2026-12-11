package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA1375ListManifestScratch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, name := range []string{"raw", "compressed", "oversized", "loose", "small-page", "legacy-zmf2"} {
		t.Run(name, func(t *testing.T) {
			if name == "legacy-zmf2" {
				t.Setenv("ZEROS3_MANIFEST_BINARY", "zmf2")
			}
			var root string
			var s *Store
			if name == "loose" {
				s, root = df49LooseStore(t)
			} else {
				root = t.TempDir()
				var e error
				s, e = OpenStore(root)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
			}
			count := 400
			if name == "small-page" {
				count = 32
			}
			for i := range count {
				key := fmt.Sprintf("prefix/k-%06d", i)
				var fields map[string]string
				if name == "compressed" || name == "oversized" {
					fields = map[string]string{"test-note": string(bytes.Repeat([]byte("manifest text "), 64))}
					if name == "oversized" {
						fields["test-note"] = string(bytes.Repeat([]byte("manifest text "), 210))
					}
				}
				_, e := s.PutObject("b", key, df72Text(i, 1024), "text/plain", fields)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			if name == "compressed" || name == "oversized" {
				b5Repack(t, root, repackOptions{TargetBytes: 2 << 20})
			}
			s, e := OpenStore(root)
			mustOK(t, e)
			t.Cleanup(func() { mustOK(t, s.Close()) })
			page, e := s.ListObjectsV2("b", "", "", "", 1000)
			mustOK(t, e)
			if s.listManifestScratchUseful(page) != (name == "raw" || name == "legacy-zmf2" || name == "compressed") {
				t.Fatal("scratch admission case", name)
			}
			var deflate, preset int
			ps := s.packSnap()
			for _, row := range page.contents {
				if loc, ok := ps.lookup(row.entry.manifestSHA256); ok {
					switch loc.codec {
					case packCodecDeflate:
						deflate++
					case packCodecPreset:
						preset++
					}
				}
			}
			if (name == "compressed" || name == "oversized") && deflate+preset < len(page.contents)*3/4 {
				t.Fatal("expected real compressed record population", name, deflate, preset)
			}
			t.Logf("MA1375 case=%s deflate=%d preset=%d", name, deflate, preset)
			expect := make([]string, len(page.contents))
			h := &packHandles{fds: &s.fds}
			for i, row := range page.contents {
				tm, e := s.manifestCreatedAt(row.entry, h)
				mustOK(t, e)
				expect[i] = string(appendISO8601(nil, tm))
			}
			h.close()
			creds := Credentials{AccessKeyID: "AKIAMA1375LOCAL001", SecretAccessKey: "MA1375LocalTestFixtureOnly012345678"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			t.Cleanup(server.Close)
			for slot := range 4 {
				slot := slot
				t.Run(fmt.Sprintf("signed-%d", slot), func(t *testing.T) {
					t.Parallel()
					resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
					body, e := io.ReadAll(resp.Body)
					mustOK(t, e)
					mustOK(t, resp.Body.Close())
					if resp.StatusCode != http.StatusOK {
						t.Fatal("signed LIST", resp.StatusCode)
					}
					var parsed struct {
						Contents []struct{ Key, LastModified string }
					}
					mustOK(t, xml.Unmarshal(body, &parsed))
					if len(parsed.Contents) != len(expect) {
						t.Fatal("response length", len(parsed.Contents), len(expect))
					}
					for i, row := range parsed.Contents {
						if row.Key != page.contents[i].key || row.LastModified != expect[i] {
							t.Fatal("wrong LIST row", i, row)
						}
					}
				})
			}
		})
	}
}
