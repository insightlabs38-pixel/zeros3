package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeRootCohort(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_HISTORY_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	for _, shape := range []string{"distinct", "nearby", "many-short"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const n = 100
			const size = 8192
			for i := range n {
				off := i * size
				key := "k"
				if shape == "nearby" {
					off = 0
				}
				if shape == "many-short" {
					key = fmt.Sprintf("k-%03d", i/4)
				}
				body := bytes.Clone(source[off : off+size])
				if shape == "nearby" {
					copy(body[(i*17)%(size-32):], fmt.Sprintf("version-%06d", i))
				}
				e = func() error {
					defer s.beginOp()()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
					if e != nil {
						return e
					}
					_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					return e
				}()
				if e != nil {
					t.Fatal(e)
				}
			}
			obs := map[string][]string{}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "newest", Candidates: 2, AllowDelta: true, MinObject: 4096}, Profile: "archive"}
			pol.observeDiscovery = func(g *rgGraph, v int32, cs rgCandSet) {
				k := hex.EncodeToString(g.nodes[v].sha[:])
				for _, u := range cs.singles {
					obs[k] = append(obs[k], hex.EncodeToString(g.nodes[u].sha[:]))
				}
				if obs[k] == nil {
					obs[k] = []string{}
				}
			}
			started := time.Now()
			rep, e := s.AuthorityOptimize(context.Background(), pol)
			if e != nil {
				t.Fatal(e)
			}
			b, e := json.Marshal(obs)
			if e != nil {
				t.Fatal(e)
			}
			p, e := json.Marshal(rep.Planned)
			if e != nil {
				t.Fatal(e)
			}
			if rep.Discovery == nil {
				t.Fatal("no discovery")
			}
			t.Logf("shape=%s observed=%d roots=%d nodes=%d options=%d exact-discovery=%x planned=%x elapsed=%v", shape, len(obs), rep.Discovery.RootCandidates, rep.Nodes, rep.Options, sha256.Sum256(b), sha256.Sum256(p), time.Since(started))
		})
	}
}
