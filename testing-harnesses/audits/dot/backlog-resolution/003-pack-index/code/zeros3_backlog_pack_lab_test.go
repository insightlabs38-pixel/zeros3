//go:build backloglab

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Build exactly the same raw native records in both implementations. Fixture
// creation is excluded from Finish and checkPackRecords timing.
func backlogPreparePack(tb testing.TB, s *Store, n, size int) *packBuilder {
	b, e := s.newPackBuilder(tierHot, nil, n)
	if e != nil {
		tb.Fatal(e)
	}
	data := make([]byte, size)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint64(data, uint64(i))
		b.Add(sha256.Sum256(data), data)
	}
	return b
}

func BenchmarkBacklogPackFinish(b *testing.B) {
	for _, n := range []int{8, 4096, 65536} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				p := backlogPreparePack(b, s, n, 64)
				b.StartTimer()
				path, entries, e := p.Finish()
				b.StopTimer()
				if e != nil {
					b.Fatal(e)
				}
				_, e = verifyPackExact(path, entries, p.sum)
				if e != nil {
					b.Fatal(e)
				}
				b.Logf("record count %d: body %x", n, p.sum)
				if e = os.Remove(path); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func BenchmarkBacklogPackHeaders(b *testing.B) {
	for _, c := range []struct{ n, size int }{{65536, 64}, {4096, 4096}, {256, 65536}} {
		b.Run(fmt.Sprintf("%d-%d", c.n, c.size), func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			p := backlogPreparePack(b, s, c.n, c.size)
			staged, entries, e := p.Finish()
			if e != nil {
				b.Fatal(e)
			}
			_, e = verifyPackExact(staged, entries, p.sum)
			if e != nil {
				b.Fatal(e)
			}
			path := filepath.Join(filepath.Dir(staged), hex.EncodeToString(p.sum[:])+packFileSuffix)
			if e = os.Rename(staged, path); e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if e = checkPackRecords(path); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
