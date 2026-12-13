package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

func ma2731Libarchive(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	f, e := os.Open(os.Getenv("MA2731_LIBARCHIVE"))
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	tr := tar.NewReader(z)
	small, wide := 0, 0
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > 2<<20 {
			continue
		}
		if h.Size <= 96<<10 {
			if small >= 800 {
				continue
			}
			small++
		} else {
			wide++
		}
		payload, e := io.ReadAll(tr)
		mustOK(t, e)
		_, e = s.PutObject("b", h.Name, payload, "application/octet-stream", nil)
		mustOK(t, e)
	}
	if small < 800 || wide == 0 {
		t.Fatal("holdout too small", small, wide)
	}
	mustOK(t, s.Close())
	return root
}

func TestMA2731ParallelRingOnlyCLI(t *testing.T) {
	stock, ring := os.Getenv("MA2731_STOCK"), os.Getenv("MA2731_RING")
	if stock == "" || ring == "" {
		t.Skip("two fixed native binaries required")
	}
	for _, lane := range []string{"cmake-member-mix", "unique-objects", "libarchive-members"} {
		t.Run(lane, func(t *testing.T) {
			var root string
			if lane == "libarchive-members" {
				root = ma2731Libarchive(t)
			} else {
				root = ma2718Corpus(t, lane)
			}
			for _, w := range []string{"1", "4"} {
				run := func(bin string) ([]byte, int64, int64) {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()
					exec := exec.CommandContext(ctx, bin, "verify", "-store", root, "-deep", "-json")
					exec.Env = append(os.Environ(), "GOGC=100", "ZEROS3_MAINT_WORKERS="+w)
					start := time.Now()
					d, e := exec.Output()
					wall := time.Since(start)
					if e != nil {
						t.Fatal(e)
					}
					return d, wall.Nanoseconds(), (exec.ProcessState.UserTime() + exec.ProcessState.SystemTime()).Nanoseconds()
				}
				expect, _, _ := run(stock)
				fresh, _, _ := run(ring)
				if !bytes.Equal(expect, fresh) {
					t.Fatal("warmup output differs")
				}
				arms := []struct{ name, bin string }{{"stock", stock}, {"ring", ring}}
				for pair := 0; pair < 6; pair++ {
					for i := range arms {
						a := arms[(i+pair)%2]
						out, wall, cpu := run(a.bin)
						if !bytes.Equal(expect, out) {
							t.Fatal("report differs", a.name, pair)
						}
						t.Logf("MA2731 lane=%s worker=%s pair=%d arm=%s wall_ns=%d cpu_ns=%d sha256=%x", lane, w, pair, a.name, wall, cpu, sha256.Sum256(out))
					}
				}
			}
		})
	}
}
