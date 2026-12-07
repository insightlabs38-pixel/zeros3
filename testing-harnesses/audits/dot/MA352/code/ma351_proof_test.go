package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA351RawStageProof(t *testing.T) {
	path, entries, sha := ma347Pack(t, 4096, -1)
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	idx := int(entries[len(entries)-1].off) + int(entries[len(entries)-1].stored)
	canonical := raw[idx : len(raw)-packFooterSize]
	for _, given := range [][]byte{nil, canonical} {
		out, e := verifyPackExactIndex(path, entries, sha, given)
		if e != nil || out.id != hex.EncodeToString(sha[:]) || out.records != len(entries) || out.size != int64(len(raw)) {
			t.Fatal(out, e)
		}
	}
	wrong := append([]byte(nil), canonical...)
	wrong[0] ^= 1
	if _, e := verifyPackExactIndex(path, entries, sha, wrong); e == nil || !strings.Contains(e.Error(), "staged index differs") {
		t.Fatal("owned writer index mismatch", e)
	}
	bad := filepath.Join(t.TempDir(), "case.tmp")
	for _, caseDef := range []struct {
		name   string
		offset int
	}{
		{"header-magic", 0}, {"header-reserved", 6}, {"record-header", packHeaderSize}, {"payload", int(entries[0].off)},
		{"late-payload", idx - 1}, {"index-last-reserved", len(raw) - packFooterSize - 1}, {"index-digest", idx}, {"footer-CRC", len(raw) - 1},
	} {
		t.Run(caseDef.name, func(t *testing.T) {
			b := append([]byte(nil), raw...)
			b[caseDef.offset] ^= 1
			if e := os.WriteFile(bad, b, 0600); e != nil {
				t.Fatal(e)
			}
			for _, given := range [][]byte{nil, canonical} {
				if _, e := verifyPackExactIndex(bad, entries, sha, given); e == nil {
					t.Fatal("invalid staged bytes accepted", caseDef.name)
				}
			}
		})
	}
}

var ma351Info packInfo

func BenchmarkMA351RawStageProof(b *testing.B) {
	for _, n := range []int{256, 4096, 65536} {
		path, entries, sha := ma347Pack(b, n, -1)
		ma351Bench(b, fmt.Sprint(n), path, entries, sha)
	}
	if path := os.Getenv("MA347_NATIVE_PACK"); path != "" {
		f, e := os.Open(path)
		if e != nil {
			b.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			b.Fatal(e)
		}
		entries, sha, e := readPackLayout(f, st.Size())
		f.Close()
		if e != nil {
			b.Fatal(e)
		}
		ma351Bench(b, "native", path, entries, sha)
	}
}
func ma351Bench(b *testing.B, n, path string, entries []packEntry, sha [32]byte) {
	index := make([]byte, len(entries)*packIndexEntrySize)
	for i, r := range entries {
		if r.codec != packCodecRaw {
			b.Fatal("not a raw fixture")
		}
		putPackIndexEntry(index[i*packIndexEntrySize:], r)
	}
	for _, mode := range []string{"implicit", "borrowed"} {
		b.Run(n+"/"+mode, func(b *testing.B) {
			var data []byte
			if mode == "borrowed" {
				data = index
			}
			b.ReportAllocs()
			for b.Loop() {
				info, e := verifyPackExactIndex(path, entries, sha, data)
				if e != nil {
					b.Fatal(e)
				}
				ma351Info = info
			}
		})
	}
}
