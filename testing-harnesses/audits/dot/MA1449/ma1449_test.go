package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA1449NativeContextStage(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	defer func() { ma1449CoverObserver = nil }()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for _, name := range []string{"compressed-curl", "compressed-nginx-jq"} {
		t.Run(name, func(t *testing.T) {
			var samples [][]byte
			dir := os.Getenv("MA1449_INPUT")
			source, expected := "curl-8.20.0.tar.gz", "fc5819cad3f9f5482669adcdc49a782c15f36d2a0715b395b06d9173593d2dc0"
			if name == "compressed-nginx-jq" {
				source, expected = "jq-1.7.1.tar.gz", "fc75b1824aba7a954ef0886371d951c3bf4b6e0a921d1aefc553f309702d6ed1"
			}
			data, e := os.ReadFile(filepath.Join(dir, source))
			mustOK(t, e)
			if fmt.Sprintf("%x", sha256.Sum256(data)) != expected || len(data) < 32*(32<<10) {
				t.Fatal("compressed file pin/size")
			}
			natural := ma1449Corpus(t, name == "compressed-nginx-jq", false)
			if len(natural) < 20 {
				t.Fatal("source family too small")
			}
			for i := 0; i < min(43, len(data)/(32<<10)); i++ {
				samples = append(samples, data[i*(32<<10):(i+1)*(32<<10)])
				if i == 4 || i == 19 {
					samples = append(samples, natural[i][:min(len(natural[i]), 32<<10)])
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
			for p := 0; p < 5; p++ {
				for j := 0; j < 3; j++ {
					arm := (p + j) % 3
					trainBytes, dictCap, calls := 0, 0, 0
					var trainNanos int64
					ma1449CoverObserver = func(r [][]byte, target int) []byte {
						for _, x := range r {
							trainBytes += len(x)
						}
						dictCap = target
						calls++
						start := time.Now()
						var d []byte
						switch arm {
						case 0:
							d = ma1449StockCover(r, target)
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
					if trainBytes <= 0 || trainBytes > 128<<10 {
						t.Fatal("natural sparse gate missed", trainBytes)
					}

					t.Logf("MA1449 cohort=%s pair=%d arm=%d train_bytes=%d dict_cap=%d native_records=%d pack=%d ns=%d trainer_ns=%d alloc=%d id=%s",
						name, p, arm, trainBytes, dictCap, ncodec, len(content), elapsed.Nanoseconds(), trainNanos, post.TotalAlloc-pre.TotalAlloc, fmt.Sprintf("%x", id[:8]))
				}
			}
		})
	}
}
