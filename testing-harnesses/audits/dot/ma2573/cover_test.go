package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func readDocs(t *testing.T, name string) [][]byte {
	f, e := os.Open(name)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	var docs [][]byte
	for len(docs) < 1152 {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 256 {
			continue
		}
		n := int(min(4096, h.Size))
		b := make([]byte, n)
		if _, e = io.ReadFull(tr, b); e != nil {
			t.Fatal(e)
		}
		docs = append(docs, b)
	}
	if len(docs) < 768 {
		t.Fatal("too few native input records")
	}
	return docs
}
func TestMA2573RepeatedCover(t *testing.T) {
	source := readDocs(t, os.Getenv("MA2573_ARCHIVE"))
	var cases [][][]byte
	for i := range 12 {
		n := 32 + (i%5)*48
		k := (i * 59) % (len(source) - n)
		cases = append(cases, source[k:k+n])
	}
	want := make([][]byte, len(cases))
	for i, docs := range cases {
		want[i] = coverPackDict(docs, 16<<10)
	}
	for rep := range 3 {
		for k := range 4 {
			arm := (k + rep) % 4
			var w coverWorkspace
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			for j, docs := range cases {
				var got []byte
				if arm < 2 {
					got = coverPackDict(docs, 16<<10)
				} else {
					got = coverPackDictOwned(docs, 16<<10, &w, arm == 3)
				}
				if !bytes.Equal(got, want[j]) {
					t.Fatalf("context bytes changed for %d/%d", arm, j)
				}
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			t.Logf("MA2573 arm=%d rep=%d n=%d ns=%d bytes=%d retained=%d", arm, rep, len(cases), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, 2*(cap(w.freq)+cap(w.last))+cap(w.joined))
		}
	}
}
