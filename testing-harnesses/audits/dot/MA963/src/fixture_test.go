package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"testing"
)

func ma957Archive(t *testing.T, filename string, mixed bool) []byte {
	t.Helper()
	f, e := os.Open(filename)
	mustOK(t, e)
	defer f.Close()
	r, e := gzip.NewReader(f)
	mustOK(t, e)
	defer r.Close()
	plain := make([]byte, 6<<20)
	_, e = io.ReadFull(r, plain)
	mustOK(t, e)
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	var at int
	for i, n := range []int{256 << 10, 2 << 20, 512 << 10, 2560 << 10, 768 << 10} {
		mode := uint16(zip.Store)
		if mixed && i%2 == 1 {
			mode = zip.Deflate
		}
		w, e := z.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("large-release-file-%02d", i), Method: mode})
		mustOK(t, e)
		_, e = w.Write(plain[at : at+n])
		mustOK(t, e)
		at += n
	}
	mustOK(t, z.Close())
	return out.Bytes()
}
