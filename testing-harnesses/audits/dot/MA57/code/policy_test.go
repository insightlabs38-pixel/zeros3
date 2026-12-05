package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA57WholePriceCachePolicy(t *testing.T) {
	for _, whole := range []float64{0, 2, -1} {
		t.Run(fmt.Sprintf("whole-%g", whole), func(t *testing.T) {
			l := df24Lab(t)
			l.close()
			cold, warm := filepath.Join(t.TempDir(), "cold"), filepath.Join(t.TempDir(), "warm")
			for _, dst := range []string{cold, warm} {
				mustOK(t, os.MkdirAll(dst, 0700))
				mustOK(t, os.CopyFS(dst, os.DirFS(l.dir)))
			}
			normal := df24Policy(OptimizePolicy{Profile: "archive", ReadWeight: 20, WholeWeight: whole})
			seed := normal
			seed.WholeWeight = 3
			solve := func(dir string, p OptimizePolicy) OptimizeReport {
				t.Helper()
				s, e := OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				r, e := s.AuthorityOptimize(t.Context(), p)
				mustOK(t, e)
				return r
			}
			a := solve(cold, normal)
			seeded := solve(warm, seed)
			b := solve(warm, normal)
			if a.Reuse == nil || seeded.Reuse == nil || b.Reuse == nil || b.Reuse.ReadHits == 0 {
				t.Fatalf("no actual read-price reuse (cold=%+v prime=%+v warm=%+v)", a.Reuse, seeded.Reuse, b.Reuse)
			}
			norm := func(x OptimizeReport) []byte {
				b, e := json.Marshal([]any{x.Planned, x.Changes})
				mustOK(t, e)
				return b
			}
			equal := bytes.Equal(norm(a), norm(b))
			t.Logf("MA57POLICY whole=%g priming=%g cold-objective=%.12g warm-objective=%.12g hits=%d changes=%d/%d same=%t cold=%x warm=%x", whole, seed.WholeWeight, a.Planned.Objective, b.Planned.Objective, b.Reuse.ReadHits, len(a.Changes), len(b.Changes), equal, sha256.Sum256(norm(a)), sha256.Sum256(norm(b)))
			if !equal {
				t.Fatal("persisted whole-price state changed an otherwise identical optimizer plan")
			}
		})
	}
}
