package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogPack205Digest(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	text, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	const size = 16 << 20
	const block = 64 << 10
	random := make([]byte, size)
	rng := rand.New(rand.NewPCG(205, 1))
	for i := 0; i < size; i += 8 {
		binary.LittleEndian.PutUint64(random[i:], rng.Uint64())
	}
	for _, mode := range []string{"text", "gzip", "mixed", "raw-text", "random", "late"} {
		for rep := 0; rep < 2; rep++ {
			t.Run(fmt.Sprintf("%s/%d", mode, rep), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if !s.packRooted() {
					t.Fatal("rooted store required")
				}
				var c *packCompressor
				if mode != "raw-text" {
					c = newPackCompressor()
				}
				b, e := s.newPackBuilderAs(tierHot, c, size/block, true)
				if e != nil {
					t.Fatal(e)
				}
				defer b.Abort()
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				cpuStart := pack205CPU()
				for i := 0; i < size; i += block {
					data := text[i : i+block]
					if mode == "gzip" || mode == "mixed" && (i/block)%2 == 0 {
						data = gz[i : i+block]
					}
					if mode == "random" || mode == "late" && i < 4<<20 {
						data = random[i : i+block]
					}
					sum := sha256.Sum256(data)
					b.Add(sum, data)
				}
				before := time.Now()
				path, entries, e := b.Finish()
				if e != nil {
					t.Fatal(e)
				}
				finish := time.Since(before)
				wall := time.Since(at)
				cpu := pack205CPU() - cpuStart
				runtime.ReadMemStats(&z)
				f, e := os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				fi, e := f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				id, e := readPackIndexIdentity(f, fi.Size())
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				if _, e = io.Copy(h, f); e != nil {
					t.Fatal(e)
				}
				f.Close()
				info, checked, e := verifyPackFile(path)
				if e != nil || len(checked) != len(entries) {
					t.Fatal(info, e, len(checked), len(entries))
				}
				var coded int
				firstCoded := -1
				for k, x := range checked {
					if x.codec != packCodecRaw {
						coded++
						if firstCoded < 0 {
							firstCoded = k
						}
					}
				}
				if mode == "random" && coded != 0 {
					t.Fatal("random control must be all raw", coded)
				}
				if id.rooted != (coded == 0) {
					t.Fatal("footer identity mode", id.rooted, coded)
				}
				if !bytes.Equal(id.bodySHA[:], b.sum[:]) {
					t.Fatal("body identity mismatch")
				}
				t.Logf("mode=%s rep=%d wall=%s finish=%s alloc_bytes=%d file_bytes=%d coded=%d rooted=%t packid=%x file_sha=%x cpu=%s first_coded=%d streamed=%t", mode, rep, wall, finish, z.TotalAlloc-a.TotalAlloc, fi.Size(), coded, id.rooted, id.bodySHA, h.Sum(nil), cpu, firstCoded, b.w.body != nil)
				// Native publication and exact verified readback from the store.
				if _, e = s.publishPack(tierHot, path, entries); e != nil {
					t.Fatal(e)
				}
				for i := 0; i < size; i += block {
					data := text[i : i+block]
					if mode == "gzip" || mode == "mixed" && (i/block)%2 == 0 {
						data = gz[i : i+block]
					}
					if mode == "random" || mode == "late" && i < 4<<20 {
						data = random[i : i+block]
					}
					sum := sha256.Sum256(data)
					got, e := s.casRead(sum)
					if e != nil || !bytes.Equal(got, data) {
						t.Fatal(i, e)
					}
				}
			})
		}
	}
}

func pack205CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
