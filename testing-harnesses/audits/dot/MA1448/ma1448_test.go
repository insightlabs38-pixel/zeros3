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
	"syscall"
	"testing"
)

func TestMA1448HotContextsOnWholePacks(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	d := os.Getenv("MA1448_WORKSPACE")
	if d == "" {
		t.Fatal("set MA1448_WORKSPACE")
	}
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
			// Independent test-only H16 pack receipts are the identity oracle
			// for the four pinned fixtures. Internally all ordinary rows are
			// reverified against their full hashes.
			expected := map[string]string{"curl-control": "51b98de13bc33da9", "libpng-family": "25df6f7b914be233", "pingora-family": "560b6d20684f0787", "zlib-family": "2c8e9677b99ba5a9"}
			path, es, e := s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
			mustOK(t, e)
			defer os.Remove(path)
			data, e := os.ReadFile(path)
			mustOK(t, e)
			proof, v, e := verifyPackFile(path)
			mustOK(t, e)
			if proof.size != int64(len(data)) || len(v) != len(es) {
				t.Fatal("incomplete pack verification")
			}
			var checked int
			for _, r := range v {
				if !isPackDict(r.codec) {
					if b, ok := entries[r.sha]; !ok || len(b) != int(r.logical) {
						t.Fatal("unknown or wrong length verified row")
					}
					checked++
				}
			}
			if checked != len(cs) {
				t.Fatal("unexpected unique record count", checked, len(cs))
			}
			id := sha256.Sum256(data)
			if fmt.Sprintf("%x", id[:8]) != expected[g.name] {
				t.Fatal("native changed the independently tested H16 result", g.name, id)
			}
			st, e := os.Stat(path)
			mustOK(t, e)
			fs, ok := st.Sys().(*syscall.Stat_t)
			if !ok {
				t.Fatal("no filesystem allocation receipt")
			}
			t.Logf("MA1448 cohort=%s verified=%d size=%d allocated=%d sha256=%x", g.name, checked, len(data), fs.Blocks*512, id)
		})
	}
}
