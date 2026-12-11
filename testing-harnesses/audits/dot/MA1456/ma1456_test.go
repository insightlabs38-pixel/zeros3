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

func TestMA1456ExactRescueWholePacks(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	d := os.Getenv("MA1456_WORKSPACE")
	if d == "" {
		t.Fatal("set MA1456_WORKSPACE")
	}
	defer func() { ma1456CaptureContext = nil }()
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
			for _, n := range []int{64, 96, 122, 256} {
				if n > len(cs) {
					continue
				}
				picked := make([]compactCandidate, n)
				for i := range picked {
					picked[i] = cs[i*len(cs)/n]
				}
				var stable [2][32]byte
				for p := 0; p < 4; p++ {
					for j := 0; j < 2; j++ {
						arm := (p + j) % 2
						var pre, post runtime.MemStats
						runtime.ReadMemStats(&pre)
						start := time.Now()
						var path string
						var es []packEntry
						var e error
						exact, price, hold := int64(0), int64(0), 0
						if arm == 0 {
							path, es, e = s.stagePack(tierHot, picked, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
						} else {
							path, es, exact, price, hold, e = ma1456ExactFallback(s, picked, read)
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&post)
						mustOK(t, e)
						b, e := os.ReadFile(path)
						mustOK(t, e)
						if exact > 0 && exact != int64(len(b)) {
							t.Fatal("exact byte accounting mismatch", exact, len(b))
						}
						id := sha256.Sum256(b)
						if arm == 1 && exact == 0 && stable[0] != id {
							t.Fatal("unchanged-stock route diverged")
						}
						if p == 0 {
							stable[arm] = id
						} else if id != stable[arm] {
							t.Fatal("nonrepeatable staged pack hash")
						}
						v, vs, e := verifyPackFile(path)
						mustOK(t, e)
						if len(es) != len(vs) || v.size != int64(len(b)) {
							t.Fatal("incomplete stage proof")
						}
						st, e := os.Stat(path)
						mustOK(t, e)
						fs, ok := st.Sys().(*syscall.Stat_t)
						if !ok {
							t.Fatal("missing filesystem blocks")
						}
						dict := 0
						if es[0].codec == packCodecPresetDict {
							dict = int(es[0].logical)
						}
						pres, rows := 0, 0
						for _, r := range vs {
							if isPackDict(r.codec) {
								continue
							}
							rows++
							if d := entries[r.sha]; len(d) != int(r.logical) {
								t.Fatal("unexpected input row")
							}
							if r.codec == packCodecPreset {
								pres++
							}
						}
						if rows != len(picked) {
							t.Fatal("unexpected verified record count")
						}
						mustOK(t, os.Remove(path))
						t.Logf("MA1456 cohort=%s n=%d pair=%d arm=%d dict=%d presets=%d pack_bytes=%d blocks=%d alloc=%d ns=%d exact_size=%d direct_net=%d held_payload=%d id=%x", g.name, n, p, arm, dict, pres, len(b), fs.Blocks*512, post.TotalAlloc-pre.TotalAlloc, ns, exact, price, hold, id[:8])
					}
				}
			}
		})
	}
}
