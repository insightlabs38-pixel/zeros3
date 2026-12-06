// Offline disposable cache layout lab. No production code, network or existing stores.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"
)

const page = int64(16 << 10)
const block = int64(4 << 10)
const capacity = int64(8192)

var cast = crc32.MakeTable(crc32.Castagnoli)

type layout int64 // zero = inline; other values = number of page slots per tag sector.
func (l layout) offsets(idx int64) (int64, int64) {
	if l <= 0 {
		pos := idx * (page + 8)
		return pos, pos + page
	}
	span := int64(l)*page + block
	g, j := idx/int64(l), idx%int64(l)
	return g*span + block + j*page, g*span + j*8
}
func tag(idx int64, b []byte) [8]byte {
	var v [8]byte
	binary.LittleEndian.PutUint64(v[:], uint64(idx))
	z := crc32.Update(0, cast, v[:])
	z = crc32.Update(z, cast, b)
	copy(v[:4], "ZRCP")
	binary.LittleEndian.PutUint32(v[4:], z)
	return v
}
func pwrite(f *os.File, b []byte, off int64) {
	n, e := f.WriteAt(b, off)
	if e != nil || n != len(b) {
		panic(fmt.Sprintf("pwrite %d/%d: %v", n, len(b), e))
	}
}
func pread(f *os.File, b []byte, off int64) bool {
	n, e := f.ReadAt(b, off)
	if e != nil && e != io.EOF {
		panic(e)
	}
	return n == len(b)
}
func (l layout) put(f *os.File, idx int64, b, buf []byte) (int, int64) {
	pos, tr := l.offsets(idx)
	v := tag(idx, b)
	if l <= 0 {
		copy(buf, b)
		copy(buf[len(b):], v[:])
		pwrite(f, buf[:len(b)+8], pos)
		return 1, int64(len(b) + 8)
	}
	pwrite(f, b, pos)
	pwrite(f, v[:], tr)
	return 2, int64(len(b) + 8)
}
func (l layout) get(f *os.File, idx, n int64, buf []byte) (bool, int) {
	pos, tr := l.offsets(idx)
	if l == 0 {
		if !pread(f, buf[:n+8], pos) || string(buf[n:n+4]) != "ZRCP" {
			return false, 1
		}
		v := tag(idx, buf[:n])
		return v == [8]byte(buf[n:n+8]), 1
	}
	if l < 0 {
		tr = pos + n
	}
	var t [8]byte
	if !pread(f, t[:], tr) || string(t[:4]) != "ZRCP" {
		return false, 1
	}
	if !pread(f, buf[:n], pos) {
		return false, 2
	}
	return t == tag(idx, buf[:n]), 2
}
func allocated(f *os.File) int64 {
	st, e := f.Stat()
	if e != nil {
		panic(e)
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func fixture(input []byte, idx int64) []byte {
	pos := (idx * 33797) % int64(len(input)-int(page))
	if idx == capacity-1 {
		return input[pos : pos+399]
	}
	return input[pos : pos+page]
}
func shape(name string, n int, seed int64) []int64 {
	r := rand.New(rand.NewSource(seed))
	var out []int64
	switch name {
	case "dense":
		for i := range n {
			out = append(out, int64(i))
		}
	case "scattered":
		for _, i := range r.Perm(int(capacity) - 1)[:n] {
			out = append(out, int64(i))
		}
	case "isolated-groups":
		for i := range 15 {
			out = append(out, int64(i)*512+int64(i+1))
		}
	case "stripe":
		for i := range n {
			out = append(out, int64(i)*8)
		}
	case "bursty":
		for i := range n {
			out = append(out, int64(i/8)*96+int64(i%8))
		}
	case "few-groups":
		for _, i := range r.Perm(512)[:n] {
			out = append(out, int64(i)+1024)
		}
	default:
		panic(name)
	}
	out = append(out, capacity-1)
	return out
}

type hitSet struct {
	ids   []int64
	index map[int64]bool
}

func makeHits(ids []int64) hitSet {
	m := map[int64]bool{}
	for _, i := range ids {
		if m[i] {
			panic("duplicate fixture")
		}
		m[i] = true
	}
	return hitSet{ids, m}
}
func layoutMain() {
	if len(os.Args) != 3 {
		panic("usage: layout SCRATCH INPUT")
	}
	root, inputPath := os.Args[1], os.Args[2]
	input, e := os.ReadFile(inputPath)
	must(e)
	if len(input) < int(2*page) {
		panic("input too short")
	}
	fmt.Printf("payload bytes=%d\n", len(input))
	for _, sh := range []string{"dense", "scattered", "stripe", "bursty", "few-groups", "isolated-groups"} {
		for rep := range 5 {
			n := 256
			if sh == "stripe" || sh == "scattered" {
				n = 480
			}
			hits := makeHits(shape(sh, n, 317+int64(rep)))
			for arm := range 4 {
				l := []layout{0, -1, 32, 512}[(rep+arm)%4]
				native(root, input, sh, rep, l, hits)
			}
		}
	}
}
func native(root string, input []byte, shape string, rep int, l layout, hits hitSet) {
	f, e := os.CreateTemp(root, "layout-")
	must(e)
	name := f.Name()
	defer os.Remove(name)
	fresh := make([]byte, page+8)
	t := time.Now()
	pc := 0
	var wb int64
	for _, idx := range hits.ids {
		p, n := l.put(f, idx, fixture(input, idx), fresh)
		pc += p
		wb += n
	}
	put := time.Since(t)
	must(f.Sync())
	physical := allocated(f)
	must(f.Close())
	f, e = os.OpenFile(filepath.Clean(name), os.O_RDWR, 0600)
	must(e)
	defer f.Close()
	rnd := rand.New(rand.NewSource(10077 + int64(rep)))
	order := slices.Clone(hits.ids)
	rnd.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	for range len(order) {
		for {
			idx := rnd.Int63n(capacity - 1)
			if !hits.index[idx] {
				order = append(order, idx)
				break
			}
		}
	}
	rnd.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	type receipt struct {
		name          string
		dur           time.Duration
		reads, checks int
	}
	rstats := []receipt{}
	for _, mode := range []string{"mix", "hit", "miss"} {
		rt := time.Now()
		reads, checked := 0, 0
		for range 5 {
			for _, idx := range order {
				if mode == "miss" && hits.index[idx] || mode == "hit" && !hits.index[idx] {
					continue
				}
				want := fixture(input, idx)
				ok, n := l.get(f, idx, int64(len(want)), fresh)
				reads += n
				if ok != hits.index[idx] || ok && !bytes.Equal(fresh[:len(want)], want) {
					panic(fmt.Sprintf("read %d: %v", idx, ok))
				}
				checked++
			}
		}
		rstats = append(rstats, receipt{mode, time.Since(rt), reads, checked})
	}
	// Corrupt a single real page after timing; changing data must turn only
	// that slot into a miss. Then write and verify it again.
	idx := hits.ids[0]
	want := fixture(input, idx)
	off, tr := l.offsets(idx)
	pwrite(f, []byte{want[0] ^ 1}, off)
	if ok, _ := l.get(f, idx, int64(len(want)), fresh); ok {
		panic("accepted changed data")
	}
	l.put(f, idx, want, fresh)
	if ok, _ := l.get(f, idx, int64(len(want)), fresh); !ok {
		panic("did not recover changed data")
	}
	if l <= 0 {
		tr = off + int64(len(want))
	}
	pwrite(f, []byte{0}, tr)
	if ok, _ := l.get(f, idx, int64(len(want)), fresh); ok {
		panic("accepted changed marker")
	}
	other := hits.ids[1]
	survivor := fixture(input, other)
	if ok, _ := l.get(f, other, int64(len(survivor)), fresh); !ok || !bytes.Equal(fresh[:len(survivor)], survivor) {
		panic("neighbor did not survive")
	}
	// All layouts support a short tail without claiming an entire page present.
	tail := fixture(input, capacity-1)
	if ok, _ := l.get(f, capacity-1, int64(len(tail)), fresh); !ok || !bytes.Equal(fresh[:len(tail)], tail) {
		panic("tail")
	}
	stat, e := f.Stat()
	must(e)
	for _, r := range rstats {
		fmt.Printf("MA217 shape=%s rep=%d slots=%d probe=%s hits=%d receipts=%d logical=%d physical=%d pwrite=%d pwrite_bytes=%d pread=%d put_ns=%d probe_ns=%d\n", shape, rep, l, r.name, len(hits.ids), r.checks, stat.Size(), physical, pc, wb, r.reads, put.Nanoseconds(), r.dur.Nanoseconds())
	}
}
