package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type ma1467Item struct {
	b    []byte
	path string
}

func ma1467Load(t *testing.T, name string) []ma1467Item {
	dir := os.Getenv("MA1467_WORKSPACE")
	values := map[string][2]string{
		"libpng":  {"lr442/inputs/libpng-1.6.51.tar.gz", "b1872484c1c5c70acc79cbb15fb366df954fa8d5dacbe7f729d858902d17933c"},
		"pingora": {"lr442/inputs/pingora-0.6.0.tar.gz", "4e4741e5781d36526f97f65595db05db382368f56b90783e8d40a38a3ab54726"},
	}
	p := values[name]
	b, e := os.ReadFile(filepath.Join(dir, p[0]))
	mustOK(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != p[1] {
		t.Fatal("input pin differs")
	}
	z, e := gzip.NewReader(bytes.NewReader(b))
	mustOK(t, e)
	defer z.Close()
	r := tar.NewReader(z)
	var out []ma1467Item
	for {
		f, e := r.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if !f.FileInfo().Mode().IsRegular() || f.Size < 16 || f.Size > 16<<10 {
			continue
		}
		d, e := io.ReadAll(r)
		mustOK(t, e)
		out = append(out, ma1467Item{d, f.Name})
	}
	if len(out) < 192 {
		t.Fatal("not enough original release members", name, len(out))
	}
	return out
}
