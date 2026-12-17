package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// df78Evict drops every store file from the page cache (fsync, then
// POSIX_FADV_DONTNEED), so the next reads come from storage.
func df78Evict(b *testing.B, root string) {
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		f.Sync()
		syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
		f.Close()
		return nil
	})
}

// BenchmarkDF78CompleteCold: CompleteOnly with the store evicted from the
// page cache before each completion (part chunks read from storage).
func BenchmarkDF78CompleteCold(b *testing.B) {
	for _, np := range []int{8} {
		b.Run(fmt.Sprintf("parts=%d", np), func(b *testing.B) {
			dir := b.TempDir()
			store, err := OpenStore(dir)
			if err != nil {
				b.Fatal(err)
			}
			defer store.Close()
			store.writeMultipartAdopt = false
			if err := store.CreateBucket("b"); err != nil {
				b.Fatal(err)
			}
			cuts, size := df78Cuts(np, uint64(np))
			body := df57Body(uint64(np)<<8, size)
			parts := df78Split(body, cuts)
			b.SetBytes(int64(size))
			var cpu int64
			b.ResetTimer()
			for i := range b.N {
				b.StopTimer()
				key := fmt.Sprintf("k%d", i)
				id, err := store.CreateMultipartUpload("b", key, "", nil)
				if err != nil {
					b.Fatal(err)
				}
				var done []completedPart
				for n, p := range parts {
					p[0] = byte(i)
					etag, err := store.UploadPart("b", key, id, n+1, p)
					if err != nil {
						b.Fatal(err)
					}
					done = append(done, completedPart{PartNumber: n + 1, ETag: etag})
				}
				df78Evict(b, dir)
				b.StartTimer()
				c0 := df59CPU()
				if _, _, err := store.CompleteMultipartUpload("b", key, id, done); err != nil {
					b.Fatal(err)
				}
				cpu += df59CPU() - c0
			}
			b.ReportMetric(float64(cpu)/float64(b.N), "cpu-ns/op")
		})
	}
}
