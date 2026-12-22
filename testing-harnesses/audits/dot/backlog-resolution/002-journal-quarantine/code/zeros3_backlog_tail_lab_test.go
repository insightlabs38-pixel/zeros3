//go:build backloglab

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkBacklogTailCopy(b *testing.B) {
	for _, size := range []int{4096, 1 << 20, 32 << 20} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			scratch := b.TempDir()
			payload := make([]byte, size)
			for i := range payload {
				payload[i] = byte(i*17 + i/257)
			}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				d, e := os.MkdirTemp(scratch, "case-")
				if e != nil {
					b.Fatal(e)
				}
				p := filepath.Join(d, "journal.log")
				f, e := os.OpenFile(p, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
				if e != nil {
					b.Fatal(e)
				}
				if _, e = f.Write(payload); e != nil {
					b.Fatal(e)
				}
				if e = f.Sync(); e != nil {
					b.Fatal(e)
				}
				b.StartTimer()
				_, e = discardJournalTail(f, p, &journalDamage{Offset: 0, Size: int64(size)}, tailVerdict{})
				b.StopTimer()
				if e != nil {
					b.Fatal(e)
				}
				f.Close()
				if e = os.RemoveAll(d); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
