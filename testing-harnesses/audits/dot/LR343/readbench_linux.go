// Scratch comparison of physically packed cached frames, not an engine format.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"
)

const indexEntry = 33 + 4 + 8 + 4

var crc = crc32.MakeTable(crc32.Castagnoli)

type sample struct {
	original string
	key      [33]byte
	raw      []byte
	segment  int
	off      int64
}

func chk(e error) {
	if e != nil {
		panic(e)
	}
}
func valid(b []byte, k [33]byte) bool {
	return len(b) >= 45 && string(b[:4]) == "ZPC1" && bytes.Equal(k[:], b[4:37]) && int(binary.LittleEndian.Uint32(b[37:41])) == len(b)-45 && binary.LittleEndian.Uint32(b[len(b)-4:]) == crc32.Checksum(b[:len(b)-4], crc)
}
func load(family string) []sample {
	files, e := os.ReadDir(family)
	chk(e)
	var out []sample
	for _, f := range files {
		n := f.Name()
		p := filepath.Join(family, n)
		v, e := os.ReadFile(p)
		chk(e)
		h, e := hex.DecodeString(n[1:])
		chk(e)
		var k [33]byte
		k[0] = n[0]
		copy(k[1:], h)
		if !valid(v, k) {
			panic("native frame changed")
		}
		out = append(out, sample{original: p, key: k, raw: v})
	}
	return out
}
func build(root string, rows []sample, cap int) ([][]byte, []string) {
	var packs [][]byte
	var names []string
	for i, r := range rows {
		if len(packs) == 0 || len(packs[len(packs)-1])+len(r.raw) > cap {
			packs = append(packs, nil)
		}
		j := len(packs) - 1
		rows[i].segment = j
		rows[i].off = int64(len(packs[j]))
		packs[j] = append(packs[j], r.raw...)
	}
	for j, p := range packs {
		path := filepath.Join(root, fmt.Sprintf("%d.pc", j))
		chk(os.WriteFile(path, p, 0600))
		names = append(names, path)
	}
	index := bytes.NewBuffer(make([]byte, 0, len(rows)*indexEntry))
	for _, r := range rows {
		index.Write(r.key[:])
		chk(binary.Write(index, binary.LittleEndian, uint32(r.segment)))
		chk(binary.Write(index, binary.LittleEndian, uint64(r.off)))
		chk(binary.Write(index, binary.LittleEndian, uint32(len(r.raw))))
	}
	chk(os.WriteFile(filepath.Join(root, "index"), index.Bytes(), 0600))
	return packs, names
}

type loc struct {
	segment int
	off     int64
	n       int
}

func readIndex(root string, packs [][]byte) (map[[33]byte]loc, time.Duration) {
	started := time.Now()
	v, e := os.ReadFile(filepath.Join(root, "index"))
	chk(e)
	if len(v)%indexEntry != 0 {
		panic("malformed scratch index")
	}
	out := make(map[[33]byte]loc, len(v)/indexEntry)
	for i := 0; i < len(v); i += indexEntry {
		q := v[i : i+indexEntry]
		var k [33]byte
		copy(k[:], q[:33])
		j := int(binary.LittleEndian.Uint32(q[33:]))
		off := int64(binary.LittleEndian.Uint64(q[37:]))
		n := int(binary.LittleEndian.Uint32(q[45:]))
		if j < 0 || j >= len(packs) || off < 0 || n <= 0 || int64(n) > int64(len(packs[j]))-off {
			panic("scratch index extent out of bounds")
		}
		if _, ok := out[k]; ok {
			panic("duplicate scratch key")
		}
		out[k] = loc{j, off, n}
	}
	return out, time.Since(started)
}

func trace(root string, rows []sample, packs [][]byte, names []string, mode string, trace []int, cap int, rep int) {
	var m map[[33]byte]loc
	var indexNS time.Duration
	if mode == "packed" || mode == "bounded" {
		m, indexNS = readIndex(root, packs)
	}
	limit := 16
	if mode == "bounded" {
		limit = 2
	}
	fs := map[int]*os.File{}
	opened := 0
	var queue []int
	var stats []int64
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	for _, i := range trace {
		r := rows[i]
		started := time.Now()
		var v []byte
		var e error
		if m == nil {
			opened++
			v, e = os.ReadFile(r.original)
		} else {
			l, ok := m[r.key]
			if !ok {
				panic("missing exact index key")
			}
			f := fs[l.segment]
			if f == nil {
				if len(queue) == limit {
					old := queue[0]
					queue = queue[1:]
					chk(fs[old].Close())
					delete(fs, old)
				}
				f, e = os.Open(names[l.segment])
				chk(e)
				fs[l.segment] = f
				queue = append(queue, l.segment)
				opened++
			}
			v = make([]byte, l.n)
			n, ex := f.ReadAt(v, l.off)
			e = ex
			if n != l.n && e == nil {
				e = io.ErrUnexpectedEOF
			}
		}
		chk(e)
		if !valid(v, r.key) {
			panic("frame verification failed")
		}
		stats = append(stats, time.Since(started).Nanoseconds())
		if !bytes.Equal(v, r.raw) {
			panic("raw record bytes differ")
		}
	}
	runtime.ReadMemStats(&b)
	for _, f := range fs {
		chk(f.Close())
	}
	slices.Sort(stats)
	fmt.Printf("cap=%d mode=%s rep=%d entries=%d reads=%d descriptors_opened=%d segments=%d index_ns=%d alloc=%d p50_ns=%d p95_ns=%d exact=true\n", cap, mode, rep, len(rows), len(trace), opened, len(names), indexNS.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, stats[len(stats)/2], stats[len(stats)*95/100])
}
func main() {
	rows := load(os.Args[1])
	n, e := strconv.Atoi(os.Args[2])
	chk(e)
	for _, cap := range []int{32768, 131072, 524288} {
		root, e := os.MkdirTemp("", "LR343-")
		chk(e)
		packs, names := build(root, rows, cap)
		q := make([]int, n)
		rand := rand.New(rand.NewPCG(443, 343))
		for i := range q {
			q[i] = rand.IntN(len(rows))
		}
		for rep := range 2 {
			for _, mode := range []string{"base", "packed", "bounded", "alias"} {
				trace(root, rows, packs, names, mode, q, cap, rep)
			}
		}
		chk(os.RemoveAll(root))
	}
}
