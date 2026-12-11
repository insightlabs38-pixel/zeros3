package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA1391SignedWindow(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	t.Setenv("ZEROS3_PACK_FDS", "256")
	for _, rich := range []bool{false, true} {
		t.Run(fmt.Sprint("rich=", rich), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 3200 {
				ident := fmt.Sprintf("tenant-%d/item-%06d", i%4, i/4)
				width := 1024
				if i%3 == 0 {
					width = 4096
				}
				var meta map[string]string
				if rich {
					meta = map[string]string{"note": string(bytes.Repeat([]byte("rich test payload "), 35))}
					if i%7 == 0 {
						_, e = s.PutObject("b", ident, df72Text(6000+i, width), "text/plain", meta)
						mustOK(t, e)
					}
				}
				_, e = s.PutObject("b", ident, df72Text(3000+i, width), "text/plain", meta)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			defer ma1391ReadWindows.Store(false)
			defer lr473ClusterMetadata.Store(false)
			for _, rank := range []bool{false, true} {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				lr473ClusterMetadata.Store(rank)
				r, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
				mustOK(t, e)
				if r.PacksWritten == 0 {
					t.Fatal("no actual repack")
				}
				s, e := OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				v, e := s.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("verification")
				}
				creds := Credentials{AccessKeyID: "AKIAMA1391LOCAL001", SecretAccessKey: "MA1391FixtureOnly0000000000"}
				signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
				srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
				defer srv.Close()
				for _, keys := range []int{100, 1000} {
					path := fmt.Sprintf("/b?list-type=2&max-keys=%d", keys)
					run := func() (out [32]byte) {
						r := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, path, nil, nil)
						h := sha256.New()
						_, e := io.Copy(h, r.Body)
						mustOK(t, e)
						mustOK(t, r.Body.Close())
						if r.StatusCode != 200 {
							t.Fatal("status", r.StatusCode)
						}
						copy(out[:], h.Sum(nil))
						return
					}
					ma1391ReadWindows.Store(false)
					want := run()
					for pair := range 9 {
						for slot := range 2 {
							mode := (pair+slot)%2 == 1
							ma1391ReadWindows.Store(mode)
							s.purgeReadCaches()
							s.fds.purge()
							a0, reads0 := ma1391Accepted.Load(), ma1391Reads.Load()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							t0 := time.Now()
							got := run()
							dt := time.Since(t0)
							runtime.ReadMemStats(&b)
							if got != want {
								t.Fatal("signed response changed", rank, keys, mode)
							}
							t.Logf("MA1391 rich=%t rank=%t keys=%d mode=%t pair=%d accept=%d windows=%d ns=%d alloc=%d", rich, rank, keys, mode, pair, ma1391Accepted.Load()-a0, ma1391Reads.Load()-reads0, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
			}
		})
	}
}
