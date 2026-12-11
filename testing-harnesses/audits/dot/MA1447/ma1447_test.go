package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA1447HotContextsOnWholePacks(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	d := os.Getenv("MA1447_WORKSPACE")
	if d == "" {
		t.Fatal("set MA1447_WORKSPACE")
	}
	def := ma1447TrainHook
	defer func() { ma1447TrainHook = def }()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	items := []struct{ name, archive, sum string }{
		{"curl-control", "lr464/corpus/curl-8.23.0.tar.gz", "e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49"},
		{"libpng-family", "lr442/inputs/libpng-1.6.51.tar.gz", "b1872484c1c5c70acc79cbb15fb366df954fa8d5dacbe7f729d858902d17933c"},
		{"pingora-family", "lr442/inputs/pingora-0.6.0.tar.gz", "4e4741e5781d36526f97f65595db05db382368f56b90783e8d40a38a3ab54726"},
		{"zlib-family", "ma1171/inputs/zlib-1.4.tar.gz", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584"},
	}
	for _, g := range items {
		t.Run(g.name, func(t *testing.T) {
			in, e := os.ReadFile(filepath.Join(d, g.archive))
			mustOK(t, e)
			if fmt.Sprintf("%x", sha256.Sum256(in)) != g.sum {
				t.Fatal("archive pin mismatch")
			}
			gz, e := gzip.NewReader(bytes.NewReader(in))
			mustOK(t, e)
			tr := tar.NewReader(gz)
			entries := map[[32]byte][]byte{}
			var cs []compactCandidate
			for {
				m, e := tr.Next()
				if e == io.EOF {
					break
				}
				mustOK(t, e)
				if !m.FileInfo().Mode().IsRegular() || m.Size < 64 || m.Size > 4096 {
					continue
				}
				body, e := io.ReadAll(tr)
				mustOK(t, e)
				h := sha256.Sum256(body)
				if _, ok := entries[h]; ok {
					continue
				}
				entries[h] = body
				cs = append(cs, compactCandidate{sum: h, size: int64(len(body))})
			}
			mustOK(t, gz.Close())
			if len(cs) < 64 {
				t.Fatal("undersized natural cohort", len(cs))
			}
			read := func(h [32]byte) ([]byte, error) {
				b := entries[h]
				if b == nil {
					return nil, errors.New("missing data")
				}
				return b, nil
			}
			var stable [3][32]byte
			for p := 0; p < 4; p++ {
				for j := 0; j < 3; j++ {
					arm := (j + p) % 3
					hbits := []int{20, 18, 16}[arm]
					calls := 0
					var trained int64
					ma1447TrainHook = func(rows [][]byte, cap int) []byte {
						calls++
						x := time.Now()
						var d []byte
						if arm == 0 {
							d = coverPackDict(rows, cap)
						} else {
							d = lr498Cover(rows, cap, hbits, 1)
						}
						trained += time.Since(x).Nanoseconds()
						return d
					}
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					path, es, e := s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					elapsed := time.Since(start)
					runtime.ReadMemStats(&post)
					mustOK(t, e)
					data, e := os.ReadFile(path)
					mustOK(t, e)
					proof, v, e := verifyPackFile(path)
					mustOK(t, e)
					if proof.size != int64(len(data)) || len(v) != len(es) {
						t.Fatal("incomplete pack verification")
					}
					for _, r := range v {
						if !isPackDict(r.codec) {
							if b, ok := entries[r.sha]; !ok || len(b) != int(r.logical) {
								t.Fatal("unknown or wrong length verified row")
							}
						}
					}
					if calls != 1 {
						t.Fatal("trainer not reached once", calls)
					}
					id := sha256.Sum256(data)
					if p == 0 {
						stable[arm] = id
					} else if stable[arm] != id {
						t.Fatal("candidate produced non-repeatable pack identity")
					}
					st, e := os.Stat(path)
					mustOK(t, e)
					fs, ok := st.Sys().(*syscall.Stat_t)
					if !ok {
						t.Fatal("missing block counts")
					}
					dicts, presets := 0, 0
					for _, r := range es {
						if r.codec == packCodecPresetDict {
							dicts++
						}
						if r.codec == packCodecPreset {
							presets++
						}
					}
					mustOK(t, os.Remove(path))
					t.Logf("MA1447 cohort=%s pair=%d f=%d records=%d dicts=%d presets=%d pack_bytes=%d allocated=%d ns=%d trainer_ns=%d alloc=%d id=%x",
						g.name, p, hbits, len(cs), dicts, presets, len(data), fs.Blocks*512, elapsed.Nanoseconds(), trained, post.TotalAlloc-pre.TotalAlloc, id[:8])
				}
			}
		})
	}
}
