package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA352BoundaryRuns(t *testing.T) {
	s, e := openStoreWith(t.TempDir(), true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for j, sizes := range [][]int{nil, {1}, {31, 256<<10 - 1, 12}, {(256 << 10) - 44, 1, 1}, {16, maxPackedChunkBytes - 1, 17}, {maxPackedChunkBytes, 1, 33}} {
		b, e := s.newPackBuilder(tierHot, nil, len(sizes))
		if e != nil {
			t.Fatal(e)
		}
		for i, n := range sizes {
			p := make([]byte, n)
			p[0] = byte(i + 1)
			b.addEncoded(sha256.Sum256(p), n, p, packCodecRaw)
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := verifyPackExact(path, entries, b.sum)
		if e != nil || info.records != len(sizes) {
			t.Fatal(j, info, e)
		}
	}
}
func TestMA352HeadersEarliest(t *testing.T) {
	path, entries, id := ma347Pack(t, 65536, -1)
	canon := filepath.Join(filepath.Dir(path), fmt.Sprintf("%x.pack", id))
	if e := os.Rename(path, canon); e != nil {
		t.Fatal(e)
	}
	if e := checkPackRecords(canon); e != nil {
		t.Fatal(e)
	}
	f, e := os.OpenFile(canon, os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	for _, i := range []int{32000, 247} {
		off := int64(entries[i].off) - packRecordHeaderSize
		var p [1]byte
		if _, e = f.ReadAt(p[:], off); e != nil {
			t.Fatal(e)
		}
		p[0] ^= 1
		if _, e = f.WriteAt(p[:], off); e != nil {
			t.Fatal(e)
		}
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	if e = checkPackRecords(canon); e == nil || !strings.Contains(e.Error(), "record 247 header") {
		t.Fatal(e)
	}
}
func BenchmarkMA352PackHeaders(b *testing.B) {
	for _, n := range []int{256, 4096, 65536} {
		path, _, id := ma347Pack(b, n, -1)
		canon := filepath.Join(filepath.Dir(path), fmt.Sprintf("%x.pack", id))
		if e := os.Rename(path, canon); e != nil {
			b.Fatal(e)
		}
		ma352BenchHeader(b, fmt.Sprint(n), canon)
	}
	if p := os.Getenv("MA347_NATIVE_PACK"); p != "" {
		ma352BenchHeader(b, "native", p)
	}
}
func ma352BenchHeader(b *testing.B, n, path string) {
	b.Run(n, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if e := checkPackRecords(path); e != nil {
				b.Fatal(e)
			}
		}
	})
}
