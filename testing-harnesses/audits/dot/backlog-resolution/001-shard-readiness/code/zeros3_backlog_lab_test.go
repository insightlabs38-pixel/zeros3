//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func BenchmarkBacklogShardReady(b *testing.B) {
	for _, n := range []int{1, 16, 128, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := new(Store)
			f := make([]casStaged, n)
			for i := range f {
				f[i].sum[0], f[i].sum[1] = byte(i>>8), byte(i)
				s.shardAA[f[i].sum[0]].Store(true)
				s.setBBReady(f[i].sum[0], f[i].sum[1], true)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if made, err := s.casEnsureShardDirs(f); err != nil || len(made) != 0 {
					b.Fatal(made, err)
				}
			}
		})
	}
}

func BenchmarkBacklogCASFlush(b *testing.B) {
	for _, warm := range []bool{false, true} {
		b.Run(fmt.Sprint(warm), func(b *testing.B) {
			s, err := OpenStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			defer s.Close()
			const width = 16
			files := make([][]casStaged, b.N)
			for i := range files {
				files[i] = make([]casStaged, width)
				for j := range files[i] {
					p := make([]byte, 4096)
					binary.LittleEndian.PutUint64(p, uint64(i*width+j))
					sum := sha256.Sum256(p)
					path, e := s.casStage(p)
					if e != nil {
						b.Fatal(e)
					}
					files[i][j] = casStaged{sum: sum, tmp: path}
				}
				if warm {
					if _, e := s.casEnsureShardDirs(files[i]); e != nil {
						b.Fatal(e)
					}
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for _, f := range files {
				if e := s.casFlushFiles(f); e != nil {
					b.Fatal(e)
				}
			}
			b.StopTimer()
			for i, f := range files {
				for j, rec := range f {
					got, e := s.casRead(rec.sum)
					p := make([]byte, 4096)
					binary.LittleEndian.PutUint64(p, uint64(i*width+j))
					if e != nil || !bytes.Equal(got, p) {
						b.Fatalf("read %d/%d: %v", i, j, e)
					}
				}
			}
		})
	}
}
