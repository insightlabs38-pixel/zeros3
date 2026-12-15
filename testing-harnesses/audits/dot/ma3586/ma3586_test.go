package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA3586PackedReleaseComposition(t *testing.T) {
	useProductionLayout(t)
	setDirectPack(t, 1<<20, 4<<20, false)
	initialNoPrefix := ingestAblate.noPrefix
	defer func() { ingestAblate.noPrefix = initialNoPrefix; ma3586Mode.Store(0) }()
	for _, which := range []string{"curl", "cmake"} {
		fenv := os.Getenv("MA3586_" + which)
		if fenv == "" {
			t.Fatal("missing pinned release fixture directory")
		}
		read := func(name string) []byte { b, e := os.ReadFile(filepath.Join(fenv, name)); mustOK(t, e); return b }
		var first, last []byte
		if which == "curl" {
			first = append(read("curl-8.19.0.tar.gz"), read("curl-8.20.0.tar.gz")...)
			last = read("curl-8.21.0.tar.gz")
		} else {
			first = read("cmake-4.3.5.tar.gz")
			last = read("cmake-4.3.6.tar.gz")
		}
		if len(first) < minMultipartPartSize {
			t.Fatal("invalid test part split")
		}
		want := `"` + manualMultipartETag([][]byte{first, last}) + `"`
		for _, prefix := range []bool{true, false} {
			t.Run(which+map[bool]string{true: "-settled", false: "-no-prefix"}[prefix], func(t *testing.T) {
				ingestAblate.noPrefix = !prefix
				const region = "us-east-1"
				creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
				signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
				run := func(r, m int) {
					t.Helper()
					dir, e := os.MkdirTemp(t.TempDir(), "composition")
					mustOK(t, e)
					defer os.RemoveAll(dir)
					s, e := OpenStore(dir)
					mustOK(t, e)
					defer func() { mustOK(t, s.Close()) }()
					ts := httptest.NewServer(NewServer(s, creds, region))
					defer ts.Close()
					mustOK(t, doCreateBucket(t, ts.Client(), ts.URL, signer, "b"))
					id := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "mp")
					ma3586Mode.Store(uint32(m & 3))
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					et1, c1, detail := doUploadPart(t, ts.Client(), ts.URL, signer, "b", "mp", id, 1, first)
					if c1 != http.StatusOK {
						t.Fatalf("signed first part: %d %s", c1, detail)
					}
					et2, c2, detail := doUploadPart(t, ts.Client(), ts.URL, signer, "b", "mp", id, 2, last)
					if c2 != http.StatusOK {
						t.Fatalf("signed final part: %d %s", c2, detail)
					}
					if prefix {
						df78WaitPrefix(t, s, id, 2)
					}
					s.mu.Lock()
					up := s.uploads[id]
					p1, p2 := up.parts[1], up.parts[2]
					ready := 0
					if up.prefix != nil {
						ready = len(up.prefix.parts)
					}
					s.mu.Unlock()
					done, status, detail := doCompleteMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "mp", id, []completedPartXML{{PartNumber: 1, ETag: et1}, {PartNumber: 2, ETag: et2}})
					s.prefixWG.Wait()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if status != 200 || done.ETag != want {
						t.Fatalf("signed completion: %d %s", status, detail)
					}
					if prefix && ready != 2 || !prefix && ready != 0 {
						t.Fatalf("invalid requested prefix routing: %d", ready)
					}
					raw := 0
					for _, p := range []*multipartPart{p1, p2} {
						for _, ref := range p.chunks {
							sum, e := decodeHexSHA256(ref.SHA256)
							mustOK(t, e)
							if l, ok := s.packLookup(sum); ok && l.codec == packCodecRaw {
								raw++
							}
						}
					}
					if raw < 32 {
						t.Fatalf("raw fixture populated only %d verified references", raw)
					}
					got := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/mp", nil, nil)
					data, e := io.ReadAll(got.Body)
					got.Body.Close()
					mustOK(t, e)
					if got.StatusCode != 200 || len(data) != len(first)+len(last) || !bytes.Equal(data[:len(first)], first) || !bytes.Equal(data[len(first):], last) {
						t.Fatal("signed release GET changed")
					}
					t.Logf("MA3586 price shape=%s r=%d mode=%d ns=%d alloc=%d ready=%d rawRefs=%d", t.Name(), r, m, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, ready, raw)
				}
				pairs := 3
				if os.Getenv("MA3586_RACE") == "1" {
					pairs = 1
				}
				for r := 0; r < pairs; r++ {
					for _, m := range [][]int{{0, 1, 2, 3, 4}, {4, 3, 2, 1, 0}, {2, 0, 3, 4, 1}}[r] {
						run(r, m)
					}
				}
			})
		}
	}
	t.Log("MA3586 exact: release corpus signed complete and bytes, actual raw packs and route")
}
