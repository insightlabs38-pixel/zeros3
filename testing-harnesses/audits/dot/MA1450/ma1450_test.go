package main

import (
	"crypto/sha256"
	"errors"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1450NativeContextStage(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	defer func() { ma1450ProbeStats = nil; ma1450ProbeArm = 0 }()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for _, name := range []string{"curl-holdout", "nginx-jq-holdout", "sparse-compressible"} {
		t.Run(name, func(t *testing.T) {
			var samples [][]byte
			k := 44
			if name == "sparse-compressible" {
				for i := range k {
					if i == 8 || i == 31 {
						samples = append(samples, df72Text(i, 32<<10))
					} else {
						samples = append(samples, b4Body(177000+i, 32<<10))
					}
				}
			} else {
				all := ma1450Corpus(t, name == "nginx-jq-holdout", true)
				if len(all) < k {
					t.Fatal("need large training cohort", len(all))
				}
				for i := range k {
					samples = append(samples, all[i*len(all)/k])
				}
			}
			by := map[[32]byte][]byte{}
			var cs []compactCandidate
			for _, v := range samples {
				h := sha256.Sum256(v)
				if _, ok := by[h]; ok {
					continue
				}
				by[h] = v
				cs = append(cs, compactCandidate{sum: h, size: int64(len(v))})
			}
			read := func(h [32]byte) ([]byte, error) {
				d := by[h]
				if d == nil {
					return nil, errors.New("missing cohort input")
				}
				return d, nil
			}
			var baseline [32]byte
			have := false
			for p := 0; p < 4; p++ {
				for j := 0; j < 3; j++ {
					arm := (p + j) % 3
					calls, lc, cc, rr := 0, 0, 0, 0
					ma1450ProbeArm = arm
					ma1450ProbeStats = func(m *ma1450Memo) { calls++; lc = m.legacy; cc = m.cover; rr = m.reused }

					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					path, entries, err := s.stagePack(tierCold, cs, read, func(c compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					elapsed := time.Since(start)
					runtime.ReadMemStats(&post)
					mustOK(t, err)
					content, err := os.ReadFile(path)
					mustOK(t, err)
					id := sha256.Sum256(content)
					if !have {
						baseline = id
						have = true
					}
					if id != baseline {
						t.Fatalf("different exact pack at arm %d", arm)
					}
					proof, ep, err := verifyPackFile(path)
					mustOK(t, err)
					if proof.size != int64(len(content)) || len(ep) != len(entries) || len(entries) < len(cs) {
						t.Fatal("pack proof mismatch")
					}
					ncodec := 0
					for _, e := range entries {
						if e.codec == packCodecNative {
							ncodec++
						}
					}
					mustOK(t, os.Remove(path))
					if calls != 1 || lc == 0 {
						t.Fatal("did not exercise both compression probes")
					}
					if arm < 2 && rr != 0 || arm == 2 && rr == 0 {
						t.Fatal("probe control incorrect", arm, lc, cc, rr)
					}
					t.Logf("MA1450 cohort=%s pair=%d arm=%d legacy=%d cover=%d reused=%d pack=%d ns=%d alloc=%d id=%x", name, p, arm, lc, cc, rr, len(content), elapsed.Nanoseconds(), post.TotalAlloc-pre.TotalAlloc, id[:8])
				}
			}
		})
	}
}
