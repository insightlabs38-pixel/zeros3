package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func lr51Put(s *Store, key string, data []byte) error {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func TestLR51NativeWire(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	assets := []string{"oa-embedding-holdout.bin", "smol-q_proj-holdout.bin"}
	current := map[string][]byte{}
	for _, asset := range assets {
		p, e := os.ReadFile(filepath.Join(os.Getenv("LR51_MODELS"), asset))
		if e != nil {
			t.Fatal(e)
		}
		for rev := 0; rev < 3; rev++ {
			name := asset
			body := bytes.Clone(p)
			for i := 0; i < rev; i++ {
				body[9+i*503] ^= byte(i + 1)
			}
			h := fmt.Sprintf("{\"weights\":{\"dtype\":\"BF16\",\"shape\":[%d],\"data_offsets\":[0,%d]}}", len(body)/2, len(body))
			obj := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
			obj = append(obj, h...)
			obj = append(obj, body...)
			if e = lr51Put(s, name, obj); e != nil {
				t.Fatal(e)
			}
			entry, _, e := s.HeadObject("b", name)
			if e != nil {
				t.Fatal(e)
			}
			r, e := s.loadRepRoot(entry.manifestUUID)
			if e != nil {
				t.Fatal(e)
			}
			src := s.newRepSource(r.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(r.Rep)
			if e != nil || c.Rep.Kind != repKindModel {
				t.Fatalf("not model: %v", e)
			}
			t.Logf("native %s rev=%d root=%x recipe=%x members=%d", name, rev, r.Rep, sha256.Sum256(c.Rep.Recipe), len(c.Rep.Members))
			src.close()
			current[name] = obj
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.setRepMode(repModePrefer)
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatalf("deep verification: %v %v", e, v.Issues)
	}
	cred := Credentials{AccessKeyID: "fixture-lr51", SecretAccessKey: "fixture-only-do-not-use"}
	server := NewServer(s, cred, "us-east-1")
	for _, name := range assets {
		v := current[name]
		for _, q := range [][2]int{{0, len(v)}, {1, 4097}, {len(v) / 2, len(v)/2 + 4096}, {len(v) - 4097, len(v)}} {
			r := httptest.NewRequest("GET", "/b/"+name, nil)
			code := 200
			if q[0] != 0 {
				r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", q[0], q[1]-1))
				code = 206
			}
			if e = signSigV4Request(r, cred, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
				t.Fatal(e)
			}
			res := httptest.NewRecorder()
			server.ServeHTTP(res, r)
			if res.Code != code || !bytes.Equal(res.Body.Bytes(), v[q[0]:q[1]]) {
				t.Fatalf("signed range: %d", res.Code)
			}
			t.Logf("signed %s %d-%d hash=%x", name, q[0], q[1], sha256.Sum256(res.Body.Bytes()))
		}
	}
}
