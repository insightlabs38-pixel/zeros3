package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"time"
)

const maxEntry = 64 << 20

var cast = crc32.MakeTable(crc32.Castagnoli)

type row struct {
	off  int64
	size int
}
type packed struct {
	f          *os.File
	rows       map[string]row
	indexBytes int
	elapsed    time.Duration
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func openPack(p string) *packed {
	start := time.Now()
	f, e := os.Open(p)
	must(e)
	s, e := f.Stat()
	must(e)
	head := make([]byte, 12)
	_, e = f.ReadAt(head, 0)
	must(e)
	if string(head[:8]) != "Z3CTY001" {
		panic("magic")
	}
	n := int(binary.LittleEndian.Uint32(head[8:]))
	if n < 1 || n > 10000 {
		panic("unexpected fixture scale")
	}
	front := make([]byte, 16+n*41)
	_, e = f.ReadAt(front, 0)
	must(e)
	if !bytes.Equal(front[:12], head) || crc32.Checksum(front[:len(front)-4], cast) != binary.LittleEndian.Uint32(front[len(front)-4:]) {
		panic("index crc")
	}
	m := map[string]row{}
	var last string
	prev := int64(len(front))
	for i := 0; i < n; i++ {
		x := front[12+i*41 : 12+(i+1)*41]
		k := string(x[0]) + hex.EncodeToString(x[1:33])
		o := int64(binary.LittleEndian.Uint32(x[33:37]))
		l := int(binary.LittleEndian.Uint32(x[37:41]))
		if k <= last || o != prev || l < 45 || l > maxEntry || o+int64(l) > s.Size() {
			panic("index order or extent")
		}
		m[k] = row{o, l}
		last = k
		prev = o + int64(l)
	}
	if prev != s.Size() {
		panic("index coverage")
	}
	return &packed{f, m, len(front) + 12, time.Since(start)}
}
func (a *packed) get(k string) []byte {
	r, ok := a.rows[k]
	if !ok {
		panic("packed key missing")
	}
	b := make([]byte, r.size)
	_, e := a.f.ReadAt(b, r.off)
	must(e)
	return b
}
func looseRead(path string) []byte {
	f, e := os.Open(path)
	must(e)
	b, e := io.ReadAll(io.LimitReader(f, maxEntry+1))
	must(f.Close())
	must(e)
	return b
}
func decode(b []byte, k string) []byte {
	if len(b) < 45 || len(b) > maxEntry || string(b[:4]) != "ZPC1" || b[4] != k[0] || hex.EncodeToString(b[5:37]) != k[1:] {
		panic("frame identity")
	}
	n := binary.LittleEndian.Uint32(b[37:41])
	if uint64(n) != uint64(len(b)-45) || crc32.Checksum(b[:len(b)-4], cast) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
		panic("frame crc")
	}
	r := flate.NewReader(bytes.NewReader(b[41 : len(b)-4]))
	out, e := io.ReadAll(io.LimitReader(r, maxEntry+1))
	must(e)
	must(r.Close())
	if len(out) > maxEntry {
		panic("decoded bound")
	}
	return out
}
func cpu() int64 {
	var u syscall.Rusage
	must(syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func main() {
	if len(os.Args) != 2 {
		panic("fixture path required")
	}
	base := os.Args[1]
	dir := filepath.Join(base, "loose")
	xs, e := os.ReadDir(dir)
	must(e)
	var keys []string
	for _, x := range xs {
		if !x.IsDir() && len(x.Name()) == 65 {
			keys = append(keys, x.Name())
		}
	}
	sort.Strings(keys)
	if len(keys) < 100 {
		panic("fixture too small")
	}
	ref := map[string][32]byte{}
	for _, k := range keys {
		b, e := os.ReadFile(filepath.Join(dir, k))
		must(e)
		ref[k] = sha256.Sum256(decode(b, k))
	}
	rng := rand.New(rand.NewPCG(5781, 97821))
	perm := append([]string(nil), keys...)
	rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
	for _, suite := range []struct {
		name   string
		keys   []string
		rounds int
	}{{"sparse", perm[:16], 36}, {"sweep", perm, 4}} {
		for r := 0; r < 4; r++ {
			arms := []int{0, 1}
			if r%2 != 0 {
				arms = []int{1, 0}
			}
			for _, arm := range arms {
				var a *packed
				var opens, indexBytes int
				var openNS int64
				if arm == 1 {
					a = openPack(filepath.Join(base, "all"))
					openNS = a.elapsed.Nanoseconds()
					indexBytes = a.indexBytes
					opens++
				}
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				cpu0 := cpu()
				n, bread := 0, 0
				for rep := 0; rep < suite.rounds; rep++ {
					for _, k := range suite.keys {
						var b []byte
						if arm == 0 {
							b = looseRead(filepath.Join(dir, k))
							opens++
						} else {
							b = a.get(k)
						}
						if got := sha256.Sum256(decode(b, k)); got != ref[k] {
							panic("checked payload differs")
						}
						n++
						bread += len(b)
					}
				}
				elapsed := time.Since(start).Nanoseconds()
				used := cpu() - cpu0
				runtime.ReadMemStats(&m1)
				if a != nil {
					must(a.f.Close())
				}
				fmt.Printf("LR875_RESULT corpus=%s round=%d arm=%d exact=%d payload_bytes=%d opens=%d index_bytes=%d index_ns=%d elapsed_ns=%d cpu_ns=%d alloc=%d\n", suite.name, r, arm, n, bread, opens, indexBytes, openNS, elapsed, used, m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
}
