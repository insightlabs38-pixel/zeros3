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
	plain := make([]byte, 2<<20)
	_, e = io.ReadFull(r, plain)
	mustOK(t, e)
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	start := 0
	for j := range 72 {
		size := 16<<10 + (j%11)*2048
		end := min(len(plain), start+size)
		mode := uint16(zip.Store)
		if mixed && j%7 == 1 {
			mode = zip.Deflate
		}
		w, e := zw.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("entry/%03d", j), Method: mode})
		mustOK(t, e)
		_, e = w.Write(plain[start:end])
		mustOK(t, e)
		start = end
	}
	mustOK(t, zw.Close())
	return out.Bytes()
}
