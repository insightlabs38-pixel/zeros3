package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNamedAuthorityAvailability2311(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	gz, e := os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("named"))
	must(s.KeepVersions("named"))
	must(s.CreateBucket("others"))
	put := func(bucket, key string, p []byte) (*objectEntry, manifestV1) {
		en, e := s.PutObject(bucket, key, p, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
		must(e)
		return en, m
	}
	p := bytes.Clone(raw[:512<<10])
	pinEntry, pinMan := put("named", "pin", p)
	must(s.authEnsurePin(&authObj{sha: sha256.Sum256(p), man: pinMan}))
	_, repMan := put("named", "rep", gz)
	root, _, e := s.repConstructAt(repMan, nil, nil, 0, true)
	must(e)
	rec := &authRecord{SHA: sha256.Sum256(gz), Size: int64(len(gz)), Gen: 1, Form: authFormRep, Root: root}
	proof := s.newAuthProofSet()
	_, _, e = proof.prove(t.Context(), rec, nil, 2, nil)
	must(e)
	proof.close()
	must(s.authPublish(rec))
	created := 0
	for _, sz := range []int{0, 256, 2048} {
		for ; created < sz; created++ {
			at := created * 23713 % (len(raw) - 4096)
			b := append(bytes.Clone(raw[at:at+4096]), []byte(fmt.Sprintf("other %d", created))...)
			_, m := put("others", fmt.Sprintf("k/%d", created), b)
			must(s.authEnsurePin(&authObj{sha: sha256.Sum256(b), man: m}))
		}
		files, e := s.authFiles()
		must(e)
		if len(files) != sz+2 {
			t.Fatal("native unrelated body inventory count", len(files), sz)
		}
		for _, a := range []struct {
			name string
			m    manifestV1
		}{{"pin", pinMan}, {"rep", repMan}} {
			t.Run(fmt.Sprintf("%d/%s", sz, a.name), func(t *testing.T) {
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start := time.Now()
						for k := 0; k < 16; k++ {
							var handled bool
							var e error
							if arm == 0 {
								handled, e = s.stockAuthAvailable2311(a.m)
							} else {
								handled, e = s.authAvailable(a.m)
							}
							must(e)
							if !handled {
								t.Fatal("named native authority not handled")
							}
						}
						wall := time.Since(start)
						runtime.ReadMemStats(&m1)
						t.Logf("actual inventory=%d form=%s arm=%d rep=%d calls=16 alloc=%d wall=%s", len(files), a.name, arm, rep, m1.TotalAlloc-m0.TotalAlloc, wall)
					}
				}
				no := a.m
				no.TotalLength++
				old, oe := s.stockAuthAvailable2311(no)
				now, ne := s.authAvailable(no)
				if !old || !now || oe == nil || ne == nil || oe.Error() != ne.Error() {
					t.Fatal("exact mismatched-size refusal", oe, ne)
				}
			})
		}
	}
	// Ordinary native signed current bytes from both source and new copies.
	for _, x := range []struct {
		k string
		p []byte
	}{{"pin", p}, {"rep", gz}} {
		_, _, e := s.CopyObject(CopyObjectRequest{SrcBucket: "named", SrcKey: x.k, DstBucket: "named", DstKey: x.k + "-copy"})
		must(e)
	}
	put("named", "pin", []byte("new visible version"))
	_, _, e = s.RestoreObjectVersion("named", "pin", pinEntry.manifestUUID)
	must(e)
	cred := Credentials{AccessKeyID: "LOCAL2311", SecretAccessKey: "NamedAvailabilityLocal"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	for _, x := range []struct {
		k string
		p []byte
	}{{"pin", p}, {"pin-copy", p}, {"rep", gz}, {"rep-copy", gz}} {
		res, b, e := cfg.signAndDo(t.Context(), http.MethodGet, syncObjectPath("named", x.k), nil, nil)
		must(e)
		if res.StatusCode != 200 || !bytes.Equal(b, x.p) {
			t.Fatal("whole signed source/copy/restore", x.k, res.StatusCode)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
