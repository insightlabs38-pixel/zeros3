package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestSQLite4374Signed(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("MA4364_DB"))
	if e != nil {
		t.Fatal(e)
	}
	src, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	src.setRepMode(repModePrefer)
	if e = src.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var split []int
	for j := 4096; j < len(raw); j += 4096 {
		if raw[j] == 0 {
			split = append(split, j)
		}
	}
	if len(split) < 32 {
		t.Fatal("missing overflow test cohort", len(split))
	}
	creds := Credentials{AccessKeyID: "MA4374", SecretAccessKey: "local-signed-fixture"}
	ts := httptest.NewServer(NewServer(src, creds, "us-east-1"))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: ts.Client()}
	put, reply, e := cfg.signAndDo(t.Context(), http.MethodPut, "/b/db", raw, map[string]string{"Content-Type": "application/x-sqlite3"})
	if e != nil || put.StatusCode != 200 {
		t.Fatal("signed SQLite ingest failed", e, string(reply))
	}
	before := src.rep.rangeReads.Load()
	sent := 0
	for j, at := range split {
		if j%5 != 0 || at+4112 >= len(raw) {
			continue
		}
		for _, win := range [][2]int{{at, at + 4}, {at + 2, at + 17}, {at + 4, at + 167}, {at + 73, at + 95}, {at + 4090, at + 4112}} {
			r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, "/b/db", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", win[0], win[1]-1)})
			if e != nil || r.StatusCode != 206 || r.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", win[0], win[1]-1, len(raw)) || !bytes.Equal(b, raw[win[0]:win[1]]) {
				t.Fatal("signed range differs", win, e)
			}
			sent++
		}
	}
	if sent < 30 || src.rep.rangeReads.Load()-before != int64(sent) {
		t.Fatal("signed request did not use SQLite representation ranges", sent, src.rep.rangeReads.Load()-before)
	}
	r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, "/b/db", nil, nil)
	if e != nil || r.StatusCode != 200 || !bytes.Equal(b, raw) {
		t.Fatal("signed whole response differs", e)
	}
	t.Logf("MA4374 exact signed SQLite structural ranges=%d and whole object", sent)
}
