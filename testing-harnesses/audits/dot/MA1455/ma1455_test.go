package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestMA1455IndependentNativeStages(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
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
				all := ma1455Corpus(t, name == "nginx-jq-holdout", true)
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
			expected := map[string]string{"curl-holdout": "b758507c5f6cc169", "nginx-jq-holdout": "408d2067666922cb", "sparse-compressible": "fff93dd5613b3bbf"}
			path, entries, err := s.stagePack(tierCold, cs, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
			mustOK(t, err)
			defer os.Remove(path)
			data, err := os.ReadFile(path)
			mustOK(t, err)
			id := sha256.Sum256(data)
			if fmt.Sprintf("%x", id[:8]) != expected[name] {
				t.Fatal("independent baseline differs", name, id)
			}
			proof, rows, err := verifyPackFile(path)
			mustOK(t, err)
			if len(entries) != len(rows) || proof.size != int64(len(data)) {
				t.Fatal("cold proof mismatch")
			}
			n := 0
			for _, e := range rows {
				if !isPackDict(e.codec) {
					if len(by[e.sha]) != int(e.logical) {
						t.Fatal("verified payload not from fixture")
					}
					n++
				}
			}
			if n != len(cs) {
				t.Fatal("lost cold record")
			}
			t.Logf("MA1455 cold cohort=%s records=%d bytes=%d full_sha=%x", name, n, len(data), id)
		})
	}
}
