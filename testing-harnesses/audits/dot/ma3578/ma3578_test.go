package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3578ActualAssembly(t *testing.T) {
	useProductionLayout(t)
	for _, shape := range []string{"loose", "raw-serial", "raw-pipe", "compressed-pipe", "small-raw"} {
		t.Run(shape, func(t *testing.T) {
			packed := shape != "loose"
			if packed {
				setDirectPack(t, 1<<20, 1<<20, shape == "compressed-pipe")
			} else {
				setDirectPack(t, 1<<49, 1<<20, false)
			}
			nproc := 2
			if shape == "raw-serial" {
				nproc = 1
			}
			previous := runtime.GOMAXPROCS(nproc)
			defer runtime.GOMAXPROCS(previous)

			s, dir := dpOpenStore(t)
			size := 11 << 20
			cuts := []int{(5 << 20) + 79, (10 << 20) + 125, size}
			if shape == "small-raw" {
				size = 4 << 20
				cuts = []int{size}
			}
			body := genRandomBytes(60193, size)
			if shape == "compressed-pipe" {
				for off := 0; off+4096 <= len(body); off += 4096 {
					for j := 1024; j < 4096; j += 1024 {
						copy(body[off+j:off+j+1024], body[off:off+1024])
					}
				}
			}
			id, e := s.CreateMultipartUpload("b", "mp", "application/octet-stream", nil)
			mustOK(t, e)
			var requested []completedPart
			prev := 0
			for i, end := range cuts {
				etag, e := s.UploadPart("b", "mp", id, i+1, body[prev:end])
				mustOK(t, e)
				requested = append(requested, completedPart{PartNumber: i + 1, ETag: etag})
				prev = end
			}
			s.mu.Lock()
			var parts []*multipartPart
			for i := range requested {
				parts = append(parts, s.uploads[id].parts[i+1])
			}
			s.mu.Unlock()
			if !packed {
				for _, part := range parts {
					for _, ref := range part.chunks {
						h, e := decodeHexSHA256(ref.SHA256)
						mustOK(t, e)
						if _, ok := s.packLookup(h); ok {
							t.Fatal("true loose fixture has a packed reference")
						}
					}
				}
			}
			if packed {
				_, p := dpCounts(t, dir)
				if p == 0 {
					t.Fatal("missing packed fixture")
				}
			}
			if packed {
				var counts [256]int
				for _, p := range parts {
					for _, ref := range p.chunks {
						sum, e := decodeHexSHA256(ref.SHA256)
						mustOK(t, e)
						if loc, ok := s.packLookup(sum); ok {
							counts[loc.codec]++
						}
					}
				}
				if shape == "compressed-pipe" {
					compressed := 0
					for k, n := range counts {
						if byte(k) != packCodecRaw {
							compressed += n
						}
					}
					if compressed == 0 {
						t.Fatal("fixture has no compressed pack records")
					}
				} else if counts[packCodecRaw] == 0 {
					t.Fatal("fixture has no raw pack records")
				}
				t.Logf("actual raw pack refs=%d non-raw=%d", counts[packCodecRaw], func() int {
					z := 0
					for k, n := range counts {
						if byte(k) != packCodecRaw {
							z += n
						}
					}
					return z
				}())
			}
			defer func() { ma3578EnableRawScratch.Store(false) }()
			check := func(got, expected ingestResult) {
				t.Helper()
				if !reflect.DeepEqual(got.chunks, expected.chunks) || got.size != int64(len(body)) || got.objSHA256 != sha256.Sum256(body) {
					t.Fatal("assembled canonical output changed")
				}
			}
			ma3578EnableRawScratch.Store(false)
			expected, e := s.assembleMultipart(parts, int64(len(body)), nil, 0, nil)
			mustOK(t, e)
			pairs := 5
			if os.Getenv("MA3578_RACE") == "1" {
				pairs = 1
			}
			for r := 0; r < pairs; r++ {
				seq := []int{0, 1, 2}
				if r%2 != 0 {
					seq = []int{2, 1, 0}
				}
				for _, m := range seq {
					runtime.GC()
					var a, b runtime.MemStats
					ma3578EnableRawScratch.Store(m == 1)
					runtime.ReadMemStats(&a)
					ts := time.Now()
					got, e := s.assembleMultipart(parts, int64(len(body)), nil, 0, nil)
					ns := time.Since(ts).Nanoseconds()
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					check(got, expected)
					t.Logf("MA3578 price shape=%s r=%d mode=%d ns=%d alloc=%d refs=%d", shape, r, m, ns, b.TotalAlloc-a.TotalAlloc, len(got.chunks))
				}
			}
			ma3578EnableRawScratch.Store(true)
			const region = "us-east-1"
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			var wire []completedPartXML
			for _, p := range requested {
				wire = append(wire, completedPartXML{PartNumber: p.PartNumber, ETag: p.ETag})
			}
			result, status, detail := doCompleteMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "mp", id, wire)
			want, e := multipartETag(parts)
			mustOK(t, e)
			if status != http.StatusOK || result.ETag != `"`+want+`"` {
				t.Fatalf("signed completion status=%d: %s", status, detail)
			}
			resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/mp", nil, nil)
			read, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			mustOK(t, e)
			entry, _, e := s.GetObject("b", "mp")
			mustOK(t, e)
			if resp.StatusCode != http.StatusOK || !bytes.Equal(body, read) || !reflect.DeepEqual(mustManifestFor(t, s, entry).Chunks, expected.chunks) {
				t.Fatal("signed complete read or canonical chunks mismatch")
			}
		})
	}
	t.Log("MA3578 exact: signed complete and readback across exact raw, compressed, true loose and below-guard fixtures")
}
