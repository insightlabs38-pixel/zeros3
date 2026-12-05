package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA95NativeSigned(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	s.rep.hardCodecs.Store(true)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	assets := []string{"bss-1.0-NONE.parquet", "dict-2.0-SNAPPY.parquet", "rle-2.0-SNAPPY.parquet", "alp_extended.zstd.parquet"}
	values := map[string][]byte{}
	for _, k := range assets {
		b, e := os.ReadFile(filepath.Join(os.Getenv("MA92_ASSETS"), k))
		if e != nil {
			t.Fatal(e)
		}
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		entry, e := s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.loadRepRoot(entry.manifestUUID)
		if e != nil {
			t.Fatalf("Parquet %s: %v", k, e)
		}
		src := s.newRepSource(r.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		c, e := env.open(r.Rep)
		if e != nil || c.Rep.Kind != repKindParquet {
			t.Fatalf("Parquet kind %s: %v", k, e)
		}
		t.Logf("root %s id=%x recipe=%x members=%d", k, r.Rep, sha256.Sum256(c.Rep.Recipe), len(c.Rep.Members))
		src.close()
		values[k] = b
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.setRepMode(repModePrefer)
	s.rep.hardCodecs.Store(true)
	if proof, e := s.Verify(true); e != nil || !proof.OK() {
		t.Fatalf("deep verification: %v %v", e, proof.Issues)
	}
	c := Credentials{AccessKeyID: "fixture-ma95", SecretAccessKey: "fixture-only-key"}
	srv := NewServer(s, c, "us-east-1")
	for _, k := range assets {
		p := values[k]
		for _, q := range [][2]int{{0, len(p)}, {0, min(len(p), 4096)}, {len(p) / 2, min(len(p), len(p)/2+4096)}, {len(p) - 32, len(p)}} {
			r := httptest.NewRequest("GET", "/b/"+k, nil)
			want := 200
			if q != [2]int{0, len(p)} {
				r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", q[0], q[1]-1))
				want = 206
			}
			if e = signSigV4Request(r, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
				t.Fatal(e)
			}
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != want || !bytes.Equal(w.Body.Bytes(), p[q[0]:q[1]]) {
				t.Fatalf("signed %s %v status=%d", k, q, w.Code)
			}
			t.Logf("signed %s %d-%d hash=%x", k, q[0], q[1], sha256.Sum256(w.Body.Bytes()))
		}
	}
}
