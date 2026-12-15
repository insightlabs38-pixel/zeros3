package main

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA3580SignedReplacement(t *testing.T) {
	useProductionLayout(t)
	for _, shape := range []string{"loose", "raw", "compressed"} {
		t.Run(shape, func(t *testing.T) {
			threshold := int64(1 << 20)
			if shape == "loose" {
				threshold = 1 << 49
			}
			setDirectPack(t, threshold, 1<<20, shape == "compressed")
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() {
				if s != nil {
					mustOK(t, s.Close())
				}
			}()
			const region = "us-east-1"
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			mustOK(t, doCreateBucket(t, ts.Client(), ts.URL, signer, "b"))
			const key = "prefix-test"
			id := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", key)
			create := func(seed int64, n int) []byte {
				b := genRandomBytes(seed, n)
				if shape == "compressed" {
					for x := 0; x+4096 <= len(b); x += 4096 {
						for j := 1024; j < 4096; j += 1024 {
							copy(b[x+j:x+j+1024], b[x:x+1024])
						}
					}
				}
				return b
			}
			part1 := create(7461, 5<<20)
			replacement := create(7463, (5<<20)+147)
			tail := create(7467, (1<<20)+11)
			upload := func(n int, b []byte) string {
				etag, status, detail := doUploadPart(t, ts.Client(), ts.URL, signer, "b", key, id, n, b)
				if status != http.StatusOK {
					t.Fatalf("signed part %d (%d): %s", n, status, detail)
				}
				return etag
			}
			prefix := func(n int, data ...[]byte) *multipartPart {
				df78WaitPrefix(t, s, id, n)
				s.mu.Lock()
				up := s.uploads[id]
				st := append([]byte(nil), up.prefix.states[n-1]...)
				p := up.prefix.parts[0]
				s.mu.Unlock()
				h, want := sha256.New(), sha256.New()
				mustOK(t, h.(encoding.BinaryUnmarshaler).UnmarshalBinary(st))
				for _, part := range data {
					want.Write(part)
				}
				if !bytes.Equal(h.Sum(nil), want.Sum(nil)) {
					t.Fatal("background reused stale prefix")
				}
				return p
			}
			upload(1, part1)
			previous := prefix(1, part1)
			tag := upload(1, replacement)
			current := prefix(1, replacement)
			if current == previous {
				t.Fatal("replacement retained the original prefix record")
			}
			raw, compressed := 0, 0
			for _, r := range current.chunks {
				h, e := decodeHexSHA256(r.SHA256)
				mustOK(t, e)
				if loc, ok := s.packLookup(h); ok {
					if loc.codec == packCodecRaw {
						raw++
					} else {
						compressed++
					}
				}
			}
			if shape == "loose" && raw+compressed != 0 || shape == "raw" && raw == 0 || shape == "compressed" && compressed == 0 {
				t.Fatalf("unexpected physical lane raw=%d compressed=%d", raw, compressed)
			}
			endTag := upload(2, tail)
			prefix(2, replacement, tail)
			result, status, detail := doCompleteMultipartUpload(t, ts.Client(), ts.URL, signer, "b", key, id, []completedPartXML{{PartNumber: 1, ETag: tag}, {PartNumber: 2, ETag: endTag}})
			if status != http.StatusOK || result.ETag != `"`+manualMultipartETag([][]byte{replacement, tail})+`"` {
				t.Fatalf("complete returned %d: %s", status, detail)
			}
			ts.Close()
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(dir)
			mustOK(t, e)
			reopened := httptest.NewServer(NewServer(s, creds, region))
			defer reopened.Close()
			want := append(append([]byte(nil), replacement...), tail...)
			get := func(headers map[string]string, code int, b []byte) {
				resp := doSignedRequest(t, reopened.Client(), reopened.URL, signer, http.MethodGet, "/b/"+key, nil, headers)
				data, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				if resp.StatusCode != code || !bytes.Equal(data, b) {
					t.Fatalf("reopen status=%d bytes=%d expected=%d", resp.StatusCode, len(data), len(b))
				}
			}
			get(nil, 200, want)
			cut := len(replacement)
			get(map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", cut-59, cut+73)}, 206, want[cut-59:cut+74])
		})
	}
	t.Log("MA3580 exact: genuine signed replacement, prefix wire digests, whole and seam ranges after reopen")
}
