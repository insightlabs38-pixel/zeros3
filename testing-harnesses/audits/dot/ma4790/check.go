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

func TestMA4790LiveDeleteHoldout(t *testing.T) {
	mount := os.Getenv("MA4790_FS")
	if mount == "" {
		t.Fatal("missing ext4 fixture directory")
	}
	old := detachedTailMA4790
	oldForce := txnPublicationForce
	txnPublicationForce = "txn"
	defer func() { txnPublicationForce = oldForce }()
	defer func() { detachedTailMA4790 = old }()
	type obs struct {
		code int
		body []byte
	}
	c := Credentials{AccessKeyID: "AKIAMA4790FIXTURE", SecretAccessKey: "MA4790LocalSignedDeleteFixture123456"}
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
					root, e := os.MkdirTemp(mount, "ma4790-fresh-")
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
					if !s.txnOn() {
						t.Fatal("fixture without publication units")
					}
					srv := NewServer(s, c, "us-east-1")
					detachedTailMA4790 = false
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
					detachedTailMA4790 = a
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
					j := s.journal
					j.mu.Lock()
					tailAt, end, tailCap := j.tailAt, j.writeOffset, cap(j.prevTail)
					captured := bytes.Clone(j.prevTail)
					exact := make([]byte, txnTailBytes)
					_, readErr := j.f.ReadAt(exact, end-txnTailBytes)
					j.mu.Unlock()
					must(readErr)
					if tailAt != end || !bytes.Equal(captured, exact) || a && tailCap != txnTailBytes {
						t.Fatalf("wrong retained predecessor: at=%d end=%d cap=%d exact=%t", tailAt, end, tailCap, bytes.Equal(captured, exact))
					}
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
					t.Logf("MA4790 n=%d round=%d arm=%d ns=%d bytes=%d mallocs=%d journal_bytes=%d tail_cap=%d", n, round, arm, ns, a1.TotalAlloc-a0.TotalAlloc, a1.Mallocs-a0.Mallocs, delta, tailCap)
				})
			}
		}
	}
}
