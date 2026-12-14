package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

type wrappedFile struct{ *os.File }

func (f wrappedFile) WriteTo(w io.Writer) (int64, error) { return f.File.WriteTo(w) }

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func resource() int64 {
	var r syscall.Rusage
	must(syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func digest(path string) ([32]byte, int64) {
	f, e := os.Open(path)
	must(e)
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, f)
	must(e)
	return [32]byte(h.Sum(nil)), n
}

type row struct {
	Size, CPU, Wall, GoBytes, Blocks, Bytes int64
	Round                                   int
	Arm                                     int
	Proof                                   [32]byte
}

func main() {
	if len(os.Args) != 2 {
		panic("supply disposable ext4 directory")
	}
	dir, e := os.MkdirTemp(os.Args[1], "copy-scope-")
	must(e)
	defer os.RemoveAll(dir)
	var rec []row
	rng := rand.New(rand.NewPCG(865, 11))
	for _, maxBytes := range []int64{64 << 10, 12 << 20} {
		var name = filepath.Join(dir, "source")
		payload := make([]byte, maxBytes+73)
		for j := range payload {
			payload[j] = byte(rng.Uint64())
		}
		want := sha256.Sum256(payload[:maxBytes])
		must(os.WriteFile(name, payload, 0600))
		source, e := os.OpenFile(name, os.O_RDWR, 0)
		must(e)
		must(source.Sync())
		must(source.Close())
		for round, order := range [7][3]int{{0, 1, 2}, {2, 0, 1}, {1, 2, 0}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}, {1, 2, 0}} {
			for _, arm := range order {
				src, e := os.Open(name)
				must(e)
				dst, e := os.CreateTemp(dir, "target-")
				must(e)
				var rd io.Reader = wrappedFile{src}
				if arm == 1 {
					rd = src
				}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				cpu := resource()
				start := time.Now()
				n, e := io.CopyN(dst, rd, maxBytes)
				must(e)
				must(dst.Sync())
				wall := time.Since(start).Nanoseconds()
				cpu = resource() - cpu
				runtime.ReadMemStats(&after)
				current, e := src.Seek(0, io.SeekCurrent)
				must(e)
				s, e := dst.Stat()
				must(e)
				must(src.Close())
				must(dst.Close())
				proof, sz := digest(dst.Name())
				if proof != want || n != maxBytes || sz != maxBytes || current != maxBytes {
					panic("bounded transfer differs")
				}
				rec = append(rec, row{maxBytes, cpu, wall, int64(after.TotalAlloc - before.TotalAlloc), s.Sys().(*syscall.Stat_t).Blocks * 512, n, round, arm, proof})
				must(os.Remove(dst.Name()))
			}
		}
		// Exercise exact limit-error semantics on the real source file.
		for arm := 0; arm < 2; arm++ {
			src, e := os.Open(name)
			must(e)
			dst, e := os.CreateTemp(dir, "short-")
			must(e)
			var rd io.Reader = wrappedFile{src}
			if arm == 1 {
				rd = src
			}
			n, e := io.CopyN(dst, rd, int64(len(payload))+1)
			if e != io.EOF || n != int64(len(payload)) {
				panic(fmt.Sprintf("short copy changes: arm=%d n=%d err=%v", arm, n, e))
			}
			must(src.Close())
			must(dst.Close())
			proof, sz := digest(dst.Name())
			if proof != sha256.Sum256(payload) || sz != int64(len(payload)) {
				panic("short file differs")
			}
			must(os.Remove(dst.Name()))
		}
		must(os.Remove(name))
	}
	ejson := json.NewEncoder(os.Stdout)
	ejson.SetIndent("", "  ")
	must(ejson.Encode(map[string]any{"exact_copies": len(rec), "short_exits": 4, "receipts": rec}))
}
