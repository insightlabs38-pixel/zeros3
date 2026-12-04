package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Reuses the already qualified local loopback, native preparation and exact
// signed response checks. No auth/header/parser mutation or external service.
func TestMA33SignedArchive(t *testing.T) {
	dir := os.Getenv("MA33_FIXTURES")
	family := os.Getenv("MA33_FAMILY")
	lane := os.Getenv("MA33_LANE")
	if dir == "" || family == "" || lane == "" {
		t.Skip("set fixture directory, family, and lane")
	}
	if lane != "archive" && lane != "translate" {
		t.Fatal("expected archive or translated baseline")
	}
	var v []df0Object
	for i := 0; i < 2; i++ {
		data, e := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%s.%d.gz", family, i)))
		if e != nil {
			t.Fatal(e)
		}
		v = append(v, df0Object{key: fmt.Sprintf("version/%02d", i), raw: data})
	}
	l := df0Prepare(t, lane, v)
	if l == nil {
		t.Fatal("native path did not prepare this family")
	}
	l.open() // the incumbent preparer returns a cold, closed store
	defer l.close()
	want := repKindGzip
	if lane == "translate" {
		want = repKindDeflateTranslate
	}
	forms := df0PackSizes(t, l.s, v)
	if len(forms) != 2 || forms[1]["kind"] != want {
		t.Fatalf("target did not use expected native kind %v (%+v)", want, forms)
	}
	tape := df0SignedRun(t, l, v[1], df0Queries(len(v[1].raw), 24, 9189324), 1, false)
	tape["archive_sha256"], tape["family"], tape["lane"] = fmt.Sprintf("%x", sha256.Sum256(v[1].raw)), family, lane
	df0Log(t, "MA33_SIGNED", tape)
	l.verifyOK("native replay after signed exact sample")
}
