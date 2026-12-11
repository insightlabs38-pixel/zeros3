package main

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA1390WarmManifest(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	t.Setenv("ZEROS3_PACK_FDS", "256")
	for _, shape := range []string{"repeated", "opaque"} {
		t.Run(shape, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 1200 {
				name := fmt.Sprintf("batches/item-%06d", i)
				meta := strings.Repeat("value ", 100)
				if shape == "opaque" {
					meta = base64.StdEncoding.EncodeToString(b4Body(i, 600))
				}
				_, e = s.PutObject("b", name, df72Text(4000+i, 1024), "text/plain", map[string]string{"note": meta})
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			r, e := repackStore(root, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
			mustOK(t, e)
			if r.PacksWritten == 0 {
				t.Fatal("no repack")
			}
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			page, e := s.ListObjectsV2("b", "", "", "", 1000)
			mustOK(t, e)
			if !s.listManifestScratchUseful(page) {
				t.Fatal("scratch eligibility missing")
			}
			compressed := 0
			st := s.packSnap()
			for _, row := range page.contents {
				l, ok := st.lookup(row.entry.manifestSHA256)
				if ok && (l.codec == packCodecDeflate || l.codec == packCodecPreset) {
					compressed++
				}
			}
			if compressed < 800 {
				t.Fatal("fixture did not exercise compressed reads", compressed)
			}
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("deep verify")
			}
			creds := Credentials{AccessKeyID: "AKIAMA1390LOCAL001", SecretAccessKey: "MA1390FixtureOnlyNeverReal012345"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer server.Close()
			defer ma1376XMLMode.Store(0)
			defer ma1388ReadScratch.Store(false)
			read := func() (out [32]byte) {
				resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
				h := sha256.New()
				_, e := io.Copy(h, resp.Body)
				mustOK(t, e)
				mustOK(t, resp.Body.Close())
				if resp.StatusCode != 200 {
					t.Fatal("LIST status", resp.StatusCode)
				}
				copy(out[:], h.Sum(nil))
				return
			}
			want := read()
			ma1388ReadScratch.Store(true)
			ma1376XMLMode.Store(2)
			defer ma1390ScratchMode.Store(0)
			for _, pct := range []int{0, 50, 90, 100, -1} {
				s.purgeReadCaches()
				cached := 0
				for i, row := range page.contents {
					selected := (i*7919+107)%1000 < pct*10
					if pct == -1 {
						selected = i%(len(page.contents)/8) == 0
					}
					if selected {
						_, _, e = s.HeadObject("b", row.key)
						mustOK(t, e)
						cached++
					}
				}
				visited := 0
				for _, row := range page.contents {
					if s.mcache.peek(row.entry.manifestSHA256, row.entry.manifestUUID) != nil {
						visited++
					}
				}
				if visited != cached {
					t.Fatal("cache mask did not fit", cached, visited)
				}
				sample := s.ma1390WarmSample(page)
				t.Logf("MA1390-warm lane=%s pct=%d cached=%d sample=%t", shape, pct, cached, sample)
				for pair := range 7 {
					for slot := range 3 {
						mode := (pair + slot) % 3
						ma1390ScratchMode.Store(int32(mode))
						if read() != want {
							t.Fatal("warm-up differs")
						}
						s.fds.purge()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						t0 := time.Now()
						got := read()
						dt := time.Since(t0)
						runtime.ReadMemStats(&b)
						if got != want {
							t.Fatal("signed LIST differs")
						}
						t.Logf("MA1390 lane=%s pct=%d mode=%d pair=%d ns=%d alloc=%d", shape, pct, mode, pair, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
