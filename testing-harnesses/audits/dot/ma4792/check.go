package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA4792LiveDeleteHoldout(t *testing.T) {
	mount := os.Getenv("MA4792_FS")
	if mount == "" {
		t.Fatal("missing ext4 fixture directory")
	}
	old := liveDeleteRawMA4792
	defer func() { liveDeleteRawMA4792 = old }()
	type obs struct {
		code int
		body []byte
	}
	c := Credentials{AccessKeyID: "AKIAMA4792FIXTURE", SecretAccessKey: "MA4792LocalSignedDeleteFixture123456"}
	for _, n := range []int{64, 512} {
		var xmlBody strings.Builder
		xmlBody.WriteString("<Delete>")
		keys := make([]string, n)
		for i := range n {
			keys[i] = fmt.Sprintf("live/%05d-é", i)
			fmt.Fprintf(&xmlBody, "<Object><Key>%s</Key></Object>", keys[i])
		}
		xmlBody.WriteString("</Delete>")
		body := []byte(xmlBody.String())
		payloadSHA := sha256.Sum256(body)
		var canon obs
		for round := range 6 {
			for k := range 3 {
				arm := (round + k) % 3
				a := arm == 1
				name := fmt.Sprintf("n%d/round%d/arm%d", n, round, arm)
				t.Run(name, func(t *testing.T) {
					must := func(e error) {
						t.Helper()
						if e != nil {
							t.Fatal(e)
						}
					}
					root, e := os.MkdirTemp(mount, "ma4792-fresh-")
					must(e)
					defer os.RemoveAll(root)
					s, e := OpenStore(root)
					must(e)
					defer func() {
						if s != nil {
							s.Close()
						}
					}()
					must(s.CreateBucket("b"))
					if !s.writeCompact2 {
						t.Fatal("fixture without compact DELETE writer")
					}
					srv := NewServer(s, c, "us-east-1")
					liveDeleteRawMA4792 = false
					for i, k := range keys {
						data := bytes.Repeat([]byte(fmt.Sprintf("%04d/", i)), 1+i%33)
						put := httptest.NewRequest(http.MethodPut, "/b/"+k, bytes.NewReader(data))
						put.Header.Set("Content-Type", "text/plain")
						digest := sha256.Sum256(data)
						must(signSigV4Request(put, c, "us-east-1", hex.EncodeToString(digest[:]), time.Now()))
						res := httptest.NewRecorder()
						srv.ServeHTTP(res, put)
						if res.Code != http.StatusOK {
							t.Fatalf("signed seed put status=%d body=%s", res.Code, res.Body.Bytes())
						}
					}
					s.sealSegments()
					p, e := s.ListObjectsV2("b", "", "", "", 1000)
					must(e)
					if len(p.contents) != n {
						t.Fatal("fixture missing live objects")
					}
					journal := filepath.Join(root, "journal", "visibility.log")
					before, e := os.Stat(journal)
					must(e)
					req := httptest.NewRequest(http.MethodPost, "/b?delete", bytes.NewReader(body))
					must(signSigV4Request(req, c, "us-east-1", hex.EncodeToString(payloadSHA[:]), time.Now()))
					w := httptest.NewRecorder()
					liveDeleteRawMA4792 = a
					runtime.GC()
					var a0, a1 runtime.MemStats
					runtime.ReadMemStats(&a0)
					stamp := time.Now()
					srv.ServeHTTP(w, req)
					ns := time.Since(stamp).Nanoseconds()
					runtime.ReadMemStats(&a1)
					after, e := os.Stat(journal)
					must(e)
					delta := after.Size() - before.Size()
					if delta <= 0 {
						t.Fatalf("did not measure durable delete frames: %d bytes", delta)
					}
					var result deleteResultXML
					must(xml.Unmarshal(w.Body.Bytes(), &result))
					if w.Code != 200 || len(result.Deleted) != n || len(result.Errors) != 0 {
						t.Fatalf("unexpected signed delete response %d %+v", w.Code, result)
					}
					for i, d := range result.Deleted {
						if d.Key != keys[i] {
							t.Fatal("order differs", i)
						}
					}
					if canon.code == 0 {
						canon = obs{w.Code, bytes.Clone(w.Body.Bytes())}
					}
					if w.Code != canon.code || !bytes.Equal(w.Body.Bytes(), canon.body) {
						t.Fatal("wire result differs across fresh stores")
					}
					must(s.Close())
					s = nil
					s, e = OpenStore(root)
					must(e)
					p, e = s.ListObjectsV2("b", "", "", "", 1000)
					must(e)
					if len(p.contents) != 0 {
						t.Fatal("acknowledged delete lost after reopen")
					}
					for _, i := range []int{0, n / 2, n - 1} {
						hist, _, e := s.ListVersions("b", keys[i])
						must(e)
						if len(hist) != 1 {
							t.Fatalf("history for %s has %d versions", keys[i], len(hist))
						}
					}
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatalf("reopened deep verify %+v", v)
					}
					t.Logf("MA4792 n=%d round=%d arm=%d ns=%d bytes=%d mallocs=%d journal_bytes=%d", n, round, arm, ns, a1.TotalAlloc-a0.TotalAlloc, a1.Mallocs-a0.Mallocs, delta)
				})
			}
		}
	}
}

func TestMA4792RawDeleteEncoding(t *testing.T) {
	sum := sha256.Sum256([]byte("archive manifest"))
	for i := range 397 {
		p := journalDeleteObjectPayloadV2{
			Bucket: "b", Key: fmt.Sprintf("u/é%d", i),
			Archived: journalArchivedVersionPayload{
				VersionID:      "018fedc0-9502-7000-8000-000000000001",
				ManifestUUID:   "018fedc0-9502-7000-8000-000000000002",
				ManifestSHA256: hex.EncodeToString(sum[:]),
				Size:           int64(i), ETag: strings.Repeat("a", 32),
				ContentType: "text/plain", ArchivedAt: time.Unix(1710000000, int64(i*2500100)).UTC(),
				Reason: historyReasonDeleted,
			},
		}
		stock := encodeJournalBinDelete(p)
		if len(stock) == 0 {
			t.Fatal("fixture not compact", i)
		}
		if i%4 == 1 {
			p.Archived.ContentType = "text/plain; charset=非"
		}
		if i%4 == 2 {
			p.Archived.ArchivedAt = p.Archived.ArchivedAt.In(time.FixedZone("fixture", 1800))
		}
		if i%4 == 3 {
			p.Archived.ETag = "opaque"
		}
		stock = encodeJournalBinDelete(p)
		s := &Store{writeCompact2: false}
		p2 := p
		p2.Archived.ManifestSHA256 = ""
		if got := journalBinDeleteRawMA4792(p2, sum); !bytes.Equal(stock, got) {
			t.Fatal("binary payload differed", i)
		}
		j0, e := s.marshalJournalDelete(p)
		if e != nil {
			t.Fatal(e)
		}
		j1, e := s.marshalJournalDeleteRawMA4792(p2, sum)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(j0, j1) {
			t.Fatal("legacy JSON differed", i)
		}
	}
}
