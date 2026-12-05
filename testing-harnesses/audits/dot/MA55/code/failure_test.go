package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestMA55CatalogOrdinaryFailures(t *testing.T) {
	for _, kind := range []string{"size", "generation", "row", "length", "digest"} {
		t.Run(kind, func(t *testing.T) {
			r, data := ma55Catalog(t, 8193, true)
			want := ""
			switch kind {
			case "size":
				data = append(data, 0)
				want = "invalid similarity catalog size"
			case "generation":
				r.Generation++
				want = "invalid similarity catalog version or generation"
			case "row":
				binary.LittleEndian.PutUint32(data[12+44*746:], 0)
				want = "invalid similarity catalog row"
			case "length":
				binary.LittleEndian.PutUint64(data[12+44*746+36:], ^uint64(0))
				want = "invalid similarity catalog row"
			case "digest":
				r.CatalogSHA = "wrong expected checksum"
				want = "similarity catalog digest mismatch"
			}
			path := filepath.Join(r.Directory, "catalog.zsc")
			mustOK(t, os.WriteFile(path, data, 0o600))
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			e = verifyAuthSimilarityCatalog(f, r)
			mustOK(t, f.Close())
			if e == nil || e.Error() != want {
				t.Fatalf("kind=%s error=%v want %s", kind, e, want)
			}
			t.Logf("MA55BADCAT kind=%s rejected", kind)
		})
	}
}

func TestMA55EmptyPostingWindow(t *testing.T) {
	q := &authSimilarityQuery{}
	if v, e := q.postingWindow(ma55Hot, 64); v != nil || e != nil {
		t.Fatalf("empty result changed: %v %v", v, e)
	}
	if n := testing.AllocsPerRun(100, func() { _, _ = q.postingWindow(ma55Hot, 64) }); n != 0 {
		t.Fatalf("empty catalog allocated %v objects per query", n)
	}
}
