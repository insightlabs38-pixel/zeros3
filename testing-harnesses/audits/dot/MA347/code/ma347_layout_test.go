package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func ma347Pack(t testing.TB, n, duplicate int) (string, []packEntry, [32]byte) {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	b, err := s.newPackBuilder(tierHot, nil, n)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Abort()
	for i := range n {
		j := i
		if i == duplicate {
			j = 0
		}
		var buf [32]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(j))
		d := sha256.Sum256(buf[:])
		b.addEncoded(d, len(buf), buf[:], packCodecRaw)
	}
	path, es, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return path, es, b.sum
}
func TestMA347PackLayoutExact(t *testing.T) {
	for _, n := range []int{0, 1, 255, 256, 257, 512, 4096, 65536} {
		for _, dup := range []int{-1, n - 1} {
			if dup >= 0 && n < 2 {
				continue
			}
			t.Run(fmt.Sprintf("%d/%d", n, dup), func(t *testing.T) {
				path, want, sha := ma347Pack(t, n, dup)
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				st, err := f.Stat()
				if err != nil {
					t.Fatal(err)
				}
				got, body, err := readPackLayout(f, st.Size())
				if dup >= 0 && n >= 2 {
					if err == nil || !strings.HasPrefix(err.Error(), fmt.Sprintf("pack: index entry %d repeats chunk ", dup)) || got != nil || body != sha {
						t.Fatal("duplicate", err, len(got))
					}
				} else if err != nil || body != sha || !slices.Equal(got, want) {
					t.Fatal("valid", err, len(got), len(want))
				}
			})
		}
	}
}

var ma347Sink []packEntry
var ma347Error error

func BenchmarkMA347PackLayout(b *testing.B) {
	for _, n := range []int{64, 255, 256, 512, 4096, 16384, 65536} {
		for _, mode := range []string{"valid", "duplicate-last"} {
			dup := -1
			if mode == "duplicate-last" {
				dup = n - 1
			}
			path, _, _ := ma347Pack(b, n, dup)
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) { ma347BenchFile(b, path, dup >= 0) })
		}
	}
	if path := os.Getenv("MA347_NATIVE_PACK"); path != "" {
		b.Run("native/signed-32768", func(b *testing.B) { ma347BenchFile(b, path, false) })
	}
}
func ma347BenchFile(b *testing.B, path string, dup bool) {
	f, e := os.Open(path)
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for b.Loop() {
		ma347Sink, _, ma347Error = readPackLayout(f, st.Size())
	}
	if (ma347Error != nil) != dup {
		b.Fatal(ma347Error, dup)
	}
}
