package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA286CaptureScratch(t *testing.T) {
	for _, n := range []int{2, 32, 192} {
		for variant := range 3 {
			root := t.TempDir()
			src := filepath.Join(root, "store")
			if e := os.Mkdir(src, 0700); e != nil {
				t.Fatal(e)
			}
			for j := range n {
				name := filepath.Join(src, fmt.Sprintf("rows-%06d", j))
				f, e := os.Create(name)
				if e != nil {
					t.Fatal(e)
				}
				body := make([]byte, (j%4+1)*113)
				for i := range body {
					body[i] = byte(j + i*(j%23))
				}
				if variant == 2 {
					body = append(body, bytes.Repeat([]byte{byte(j)}, 768<<10)...)
				}
				if _, e = f.Write(body); e != nil {
					t.Fatal(e)
				}
				if variant == 1 {
					if _, e = f.WriteAt(body, 128<<10); e != nil {
						t.Fatal(e)
					}
					if e = f.Truncate(256 << 10); e != nil {
						t.Fatal(e)
					}
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
			}
			var want bytes.Buffer
			first := filepath.Join(root, "reference")
			ref, e := captureStore286Old(src, first, &want, nil)
			if e != nil || ref.Files != int64(n) {
				t.Fatal("ref", n, variant, e, ref)
			}
			candidate := filepath.Join(root, "candidate")
			var initial bytes.Buffer
			report, e := captureStore(src, candidate, &initial, nil)
			if e != nil || report != ref || !bytes.Equal(initial.Bytes(), want.Bytes()) {
				t.Fatal("initial inventory", n, variant, e, report, ref)
			}
			for j := range n {
				file := fmt.Sprintf("rows-%06d", j)
				a, e := os.ReadFile(filepath.Join(first, file))
				if e != nil {
					t.Fatal(e)
				}
				b, e := os.ReadFile(filepath.Join(candidate, file))
				if e != nil {
					t.Fatal(e)
				}
				if sha256.Sum256(a) != sha256.Sum256(b) || allocatedBytes(filepath.Join(first, file)) != allocatedBytes(filepath.Join(candidate, file)) {
					t.Fatal("copy changed", variant, j)
				}
			}
			for _, x := range []string{first, candidate} {
				if e = os.RemoveAll(x); e != nil {
					t.Fatal(e)
				}
			}
			if testing.Short() {
				continue
			}
			for r := range 6 {
				for q := range 3 {
					arm := (r + q) % 3
					fn := captureStore286Old
					if arm == 1 {
						fn = captureStore
					}
					dst := filepath.Join(root, fmt.Sprintf("copied-%d-%d", r, arm))
					var inv bytes.Buffer
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					got, e := fn(src, dst, &inv, nil)
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					if e != nil || got != ref || !bytes.Equal(inv.Bytes(), want.Bytes()) {
						t.Fatal("repeat", n, variant, arm, e, got, ref)
					}
					fmt.Printf("MA286 %d %d %d %d %d %d %d %d\n", n, variant, r, arm, got.Bytes, got.Allocated, b.TotalAlloc-a.TotalAlloc, elapsed)
					if e = os.RemoveAll(dst); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
}
