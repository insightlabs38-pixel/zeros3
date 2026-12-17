package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA4774GuardedManifestLocatorSignedList(t *testing.T) {
	for _, shape := range []string{"resident", "persisted", "legacy"} {
		t.Run(shape, func(t *testing.T) {
			if shape == "legacy" {
				useLooseLayout(t, "legacy file manifests")
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("bkt"); e != nil {
				t.Fatal(e)
			}
			for i := range 768 {
				k := fmt.Sprintf("r/%05d 日本 &%%", i)
				if _, e = s.PutObject("bkt", k, []byte(k), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			if shape == "persisted" {
				const n = 32768
				b, e := s.newPackBuilder(tierCold, nil, n)
				if e != nil {
					t.Fatal(e)
				}
				payload := make([]byte, 128)
				for i := range n {
					binary.LittleEndian.PutUint64(payload, uint64(i+1))
					sum := sha256.Sum256(payload)
					b.addEncoded(sum, len(payload), payload, packCodecRaw)
				}
				p, rows, e := b.Finish()
				if e != nil || len(rows) != n {
					t.Fatal("locator seeding", len(rows), e)
				}
				if _, e = s.publishPack(tierCold, p, rows); e != nil {
					t.Fatal(e)
				}
				s.Close()
				s = nil
				original := locResidentRecords
				locResidentRecords = 1024
				t.Cleanup(func() { locResidentRecords = original })
				s, e = openStoreWith(root, true, true, false)
				if e != nil {
					t.Fatal(e)
				}
				s.locMergeWait()
				runs := 0
				for _, ix := range s.packSnap().levels {
					if ix.run != nil {
						runs++
					}
				}
				if runs == 0 {
					t.Fatal("missing persisted locator")
				}
			}
			keys, e := s.ListObjectsV2("bkt", "", "", "", 1000)
			if e != nil || len(keys.contents) != 768 {
				t.Fatal("invalid LIST fixture", e)
			}
			indexed := 0
			for _, o := range keys.contents {
				if _, ok := s.packLookup(o.entry.manifestSHA256); ok {
					indexed++
				}
			}
			if shape == "legacy" && indexed != 0 || shape != "legacy" && indexed != len(keys.contents) {
				t.Fatalf("wrong manifest representation for %s: %d packed", shape, indexed)
			}
			defer func() { manifestSingleLocatorMA4774 = false }()
			c := Credentials{AccessKeyID: "AKIAMA4774LOCALFIXTURE", SecretAccessKey: "MA4774SignedListingFixture1234567890"}
			srv := NewServer(s, c, "us-east-1")
			request := func(q string) df68Response {
				req := httptest.NewRequest(http.MethodGet, "/bkt?"+q, nil)
				empty := sha256.Sum256(nil)
				if e := signSigV4Request(req, c, "us-east-1", hex.EncodeToString(empty[:]), time.Now()); e != nil {
					t.Fatal(e)
				}
				w := httptest.NewRecorder()
				srv.ServeHTTP(w, req)
				return df68Response{w.Code, w.Header(), w.Body.Bytes()}
			}
			type arm struct {
				label   string
				variant bool
			}
			arms := []arm{{"A", false}, {"B", true}, {"A2", false}}
			q := []string{"list-type=2", "list-type=2&max-keys=20&encoding-type=url"}
			for _, query := range q {
				manifestSingleLocatorMA4774 = false
				want := request(query)
				if want.code != 200 {
					t.Fatalf("expected success: %d", want.code)
				}
				for round := range 6 {
					for k := range arms {
						a := arms[(round+k)%len(arms)]
						manifestSingleLocatorMA4774 = a.variant
						selectedListLocatorMA4774.Store(0)
						runtime.GC()
						var b0, b1 runtime.MemStats
						runtime.ReadMemStats(&b0)
						ts := time.Now()
						for range 4 {
							got := request(query)
							if got.code != want.code || !bytes.Equal(got.body, want.body) || !reflect.DeepEqual(got.hdr, want.hdr) {
								t.Fatalf("signed response differs shape=%s arm=%s", shape, a.label)
							}
						}
						ns := time.Since(ts).Nanoseconds()
						expected := int64(0)
						if shape == "persisted" && query == q[0] && a.variant {
							expected = 4
						}
						if selectedListLocatorMA4774.Load() != expected {
							t.Fatalf("locator gate shape=%s all=%t arm=%s got=%d want=%d", shape, query == q[0], a.label, selectedListLocatorMA4774.Load(), expected)
						}

						runtime.ReadMemStats(&b1)
						if remain := df64Refs(&s.fds); remain != 0 {
							t.Fatalf("%d lingering LIST descriptors", remain)
						}
						fmt.Printf("MA4774 shape=%s full=%t arm=%s round=%d ns=%d alloc=%d\n", shape, query == q[0], a.label, round, ns, b1.TotalAlloc-b0.TotalAlloc)
					}
				}
			}
			broken := keys.contents[len(keys.contents)/2].entry
			saved := broken.manifestSHA256
			broken.manifestSHA256[0] ^= 0xff
			// Both arms must still surface an unavailable/corrupt manifest.
			manifestSingleLocatorMA4774 = false
			a := request(q[0])
			manifestSingleLocatorMA4774 = true
			b := request(q[0])
			broken.manifestSHA256 = saved
			if a.code != 500 || b.code != a.code || !bytes.Equal(a.body, b.body) {
				t.Fatalf("manifest failure changed: %d vs %d", a.code, b.code)
			}
		})
	}
}
