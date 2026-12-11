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

func ma1436Corpus(t *testing.T, mixed bool) [][]byte {
	t.Helper()
	dir := os.Getenv("MA1436_INPUT")
	expected := map[string]string{
		"curl-8.23.0.tar.gz":  "e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49",
		"nginx-1.26.3.tar.gz": "69ee2b237744036e61d24b836668aad3040dda461fe6f570f1787eab570c75aa",
		"jq-1.8.2.tar.gz":     "188d03d029e8242a366d2286f07638924afe997120f6057e606f3c7a33984312",
	}
	names := []string{"curl-8.23.0.tar.gz"}
	count := 801
	if mixed {
		names = []string{"nginx-1.26.3.tar.gz", "jq-1.8.2.tar.gz"}
		count = 326
	}
	var result [][]byte
	for _, n := range names {
		b, e := os.ReadFile(filepath.Join(dir, n))
		mustOK(t, e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != expected[n] {
			t.Fatalf("wrong input archive %s", n)
		}
		zr, e := gzip.NewReader(bytes.NewReader(b))
		mustOK(t, e)
		tr := tar.NewReader(zr)
		for {
			m, e := tr.Next()
			if e == io.EOF {
				break
			}
			mustOK(t, e)
			if !m.FileInfo().Mode().IsRegular() || m.Size < 4096 || m.Size > 131072 {
				continue
			}
			v, e := io.ReadAll(tr)
			mustOK(t, e)
			if int64(len(v)) != m.Size {
				t.Fatal("short regular member")
			}
			result = append(result, v)
		}
		mustOK(t, zr.Close())
	}
	if len(result) != count {
		t.Fatalf("unexpected regular member count %d vs %d", len(result), count)
	}
	return result
}
