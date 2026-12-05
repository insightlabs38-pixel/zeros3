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

func ma81Put(s *Store, key string, data []byte) error {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func TestMA81SignedNative(t *testing.T) {
	d := t.TempDir()
	s, e := OpenStore(d)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	fixtureRoot := os.Getenv("MA81_PARQUET")
	wants := map[string][]byte{}
	for _, k := range []string{"pa_brotli.parquet", "pa_brotli_q6.parquet"} {
		data, e := os.ReadFile(filepath.Join(fixtureRoot, k))
		if e != nil {
			t.Fatal(e)
		}
		if e = ma81Put(s, k, data); e != nil {
			t.Fatal(e)
		}
		wants[k] = data
	}
	p := AuthPolicy{Strategy: "forced", AllowRep: true, MinSaving: -10, MinObject: 1, MinRepGroup: 1, HardCodecs: true, Apply: true, Order: "oldest", Workers: 1}
	rep, e := s.AuthorityMigrate(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(rep.Plans) != len(wants) {
		t.Fatal("plan count", len(rep.Plans))
	}
	identities := map[string]string{}
	for k, v := range wants {
		identities[fmt.Sprintf("%x", sha256.Sum256(v))] = k
	}
	for _, x := range rep.Plans {
		if x.Form != "rep" || identities[x.SHA] == "" {
			t.Fatalf("native Brotli was not retained: %+v", x)
		}
		t.Logf("native=%s components_bytes=%d", identities[x.SHA], x.AddedBytes)
	}
	s.Close()
	if _, e = gcCollect(d, true); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(d, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}); e != nil {
		t.Fatal(e)
	}
	o := defaultCompactOptions()
	o.MinBytes = 1
	if _, e = compactStore(d, o); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(d)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatalf("verify %v %v", e, proof.Issues)
	}
	c := Credentials{AccessKeyID: "ma81-test", SecretAccessKey: "ma81-synthetic-fixture"}
	srv := NewServer(s, c, "us-east-1")
	count := 0
	for k, v := range wants {
		for _, r := range [][2]int{{0, len(v)}, {0, 4096}, {len(v) / 3, len(v)/3 + 4096}, {len(v) - 4096, len(v)}} {
			q := httptest.NewRequest("GET", "/b/"+k, nil)
			status := 200
			if r != [2]int{0, len(v)} {
				status = 206
				q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", r[0], r[1]-1))
			}
			if e = signSigV4Request(q, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
				t.Fatal(e)
			}
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, q)
			if w.Code != status || !bytes.Equal(w.Body.Bytes(), v[r[0]:r[1]]) {
				t.Fatalf("signed %s %v: %d want %d", k, r, w.Code, status)
			}
			count++
		}
	}
	fmt.Printf("signed whole/range receipts after GC, repack, compact and reopen: %d\n", count)
}
