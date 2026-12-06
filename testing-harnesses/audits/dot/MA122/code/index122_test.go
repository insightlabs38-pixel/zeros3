package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
)

func indexPack122(t testing.TB, dir string, n int, padding int) (*packBuilder, []packEntry) {
	t.Helper()
	f, e := os.CreateTemp(dir, "stage-index-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize, entries: make([]packEntry, 0, n)}
	var hdr [packHeaderSize]byte
	putPackHeader(hdr[:])
	b.w.Write(hdr[:])
	var a [12]byte
	for i := range n {
		binary.LittleEndian.PutUint64(a[:], uint64(i))
		w := 9 + i%4
		if i == 0 && padding > 0 {
			x := make([]byte, padding)
			copy(x, a[:])
			b.addEncoded(sha256.Sum256(x), len(x), x, packCodecRaw)
		} else {
			b.addEncoded(sha256.Sum256(a[:w]), w, a[:w], packCodecRaw)
		}
	}
	return b, b.entries
}
func TestMA122IndexGeometry(t *testing.T) {
	for _, proc := range []int{1, 2} {
		old := runtime.GOMAXPROCS(proc)
		t.Run(fmt.Sprint(proc), func(t *testing.T) {
			for _, n := range []int{0, 1, 2, 255, 256, 257, 5040, 5055, 5099, 45000, 140000} {
				dir := t.TempDir()
				pad := 0
				if n == 2 {
					pad = packWriteBufBytes - packHeaderSize - 2*packRecordHeaderSize - 9 - 1
				}
				b, want := indexPack122(t, dir, n, pad)
				path, returned, e := b.Finish()
				if e != nil {
					t.Fatal(proc, n, e)
				}
				p, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				got, _, e := readPackLayout(bytes.NewReader(p), int64(len(p)))
				if e != nil || !slices.Equal(got, want) || !slices.Equal(got, returned) {
					t.Fatal("index round trip", proc, n, e)
				}
				fmt.Printf("INDEX122\t%d\t%d\t%d\t%x\n", proc, n, len(p), sha256.Sum256(p))
			}
		})
		runtime.GOMAXPROCS(old)
	}
}
func BenchmarkMA122IndexFinish(b *testing.B) {
	for _, n := range []int{512, 8192, 65536} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			dir := b.TempDir()
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				p, _ := indexPack122(b, dir, n, 0)
				b.StartTimer()
				name, _, e := p.Finish()
				if e != nil {
					b.Fatal(e)
				}
				b.StopTimer()
				os.Remove(name)
				b.StartTimer()
			}
		})
	}
}
