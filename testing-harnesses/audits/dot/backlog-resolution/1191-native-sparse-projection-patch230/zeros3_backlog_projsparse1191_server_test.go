package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogProjectionSparse1191Server(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1191_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "4d4a1dfb12f6459d594a1c5edfe3e7bb67669f2b744de7f4355a7f9ee61bd38e" {
		t.Fatal("actual content", e)
	}
	put := func(s *Store, key string, b []byte) {
		end := s.beginOp()
		defer end()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	var stores [2]*Store
	var servers [2]*Server
	var cfg [2]syncClientConfig
	for i := 0; i < 2; i++ {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		stores[i] = s
		defer s.Close()
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		for _, scope := range []string{"alpha", "beta", "gamma"} {
			for k := 0; k < 32; k++ {
				put(s, fmt.Sprintf("%s/%03d", scope, k), data[k*1024:(k+1)*1024])
			}
		}
		creds := Credentials{AccessKeyID: fmt.Sprintf("LOCAL1191SIDE%d", i), SecretAccessKey: fmt.Sprintf("LocalOnlyProjection1191Secret%d", i)}
		srv := NewServer(s, creds, "us-east-1")
		srv.projections = &projectionCache{}
		servers[i] = srv
		ts := httptest.NewServer(srv)
		defer ts.Close()
		cfg[i] = syncClientConfig{Endpoint: ts.URL, Bucket: "b", Creds: creds, Region: "us-east-1"}
	}
	run := func(prefix string, want map[string]byte) {
		var peers [2]projectionPeer
		boundary := sha256.Sum256([]byte("local-projection1191-" + prefix))
		for i := range peers {
			scope := projectionScope{bucket: "b", prefix: prefix, boundary: boundary}
			peers[i] = projectionPeer{boundary: boundary, exchange: projectionHTTP(context.Background(), cfg[i], scope)}
		}
		p, e := projectionCompare(&peers[0], &peers[1], false)
		if e != nil {
			t.Fatal(e)
		}
		if len(p.edits) != len(want) {
			t.Fatal("exact plan size", prefix, len(p.edits), len(want))
		}
		for i, x := range p.edits {
			if p.status[i] != want[x.key] {
				t.Fatal("exact status", prefix, x.key, p.status[i], want[x.key])
			}
		}
		for _, s := range servers {
			s.projections.mu.Lock()
			if len(s.projections.entries) > 2 {
				s.projections.mu.Unlock()
				t.Fatal("cache scope bound")
			}
			found := false
			for scope, c := range s.projections.entries {
				if scope.prefix == prefix {
					found = true
					if c.tree.leafGroups == nil {
						s.projections.mu.Unlock()
						t.Fatal("actual sparse server cache not used")
					}
				}
			}
			s.projections.mu.Unlock()
			if !found {
				t.Fatal("expected scope retained")
			}
		}
		t.Logf("server1191 scope=%s edits=%d rounds=%d strict=%t root0=%x root1=%x", prefix, len(p.edits), p.rounds, p.strict, peers[0].root, peers[1].root)
	}
	run("alpha", nil)
	run("beta", nil)
	put(stores[1], "alpha/001", data[32768:33792])
	put(stores[1], "alpha/033", data[33792:34816])
	run("alpha", map[string]byte{"001": 2, "033": 1})
	run("gamma", nil)
	put(stores[0], "alpha/034", data[34816:35840])
	run("alpha", map[string]byte{"001": 2, "033": 1, "034": 3})
	run("beta", nil)
	for _, s := range stores {
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("deep", e, vr.Issues)
		}
	}
}
