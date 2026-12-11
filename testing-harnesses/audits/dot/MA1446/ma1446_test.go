package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1446NativeContextStage(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	defer func() { ma1446CoverObserver = nil }()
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
				all := ma1446Corpus(t, name == "nginx-jq-holdout", true)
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
					trainBytes, dictCap, calls := 0, 0, 0
					var trainNanos int64
					ma1446CoverObserver = func(r [][]byte, target int) []byte {
						for _, x := range r {
							trainBytes += len(x)
						}
						dictCap = target
						calls++
						start := time.Now()
						var d []byte
						switch arm {
						case 0:
							d = ma1446StockCover(r, target)
						case 1:
							d = ma1444PackedCover(r, target)
						case 2:
							if trainBytes <= 128<<10 {
								d = ma1445SparseCover(r, target)
							} else {
								d = ma1444PackedCover(r, target)
							}
						}
						trainNanos += time.Since(start).Nanoseconds()
						return d
					}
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
					if calls != 1 || dictCap <= packDictMaxBytes {
						t.Fatalf("unexercised large table: calls=%d cap=%d name=%s", calls, dictCap, name)
					}
					if name == "sparse-compressible" && trainBytes > 128<<10 {
						t.Fatal("sparse gate missed", trainBytes)
					}
					if name != "sparse-compressible" && trainBytes <= 128<<10 {
						t.Fatal("dense gate missed", trainBytes)
					}
					t.Logf("MA1446 cohort=%s pair=%d arm=%d train_bytes=%d dict_cap=%d native_records=%d pack=%d ns=%d trainer_ns=%d alloc=%d id=%s",
						name, p, arm, trainBytes, dictCap, ncodec, len(content), elapsed.Nanoseconds(), trainNanos, post.TotalAlloc-pre.TotalAlloc, fmt.Sprintf("%x", id[:8]))
				}
			}
		})
	}
}
