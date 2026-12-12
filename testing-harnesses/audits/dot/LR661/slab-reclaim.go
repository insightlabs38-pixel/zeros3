package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"syscall"
)

const pg = 16 << 10
const block = 4 << 10

type access struct {
	o int
	p int64
}

func tag(b []byte, idx int64, out []byte) {
	var hashID [8]byte
	binary.LittleEndian.PutUint64(hashID[:], uint64(idx))
	copy(out, []byte("ZRCP"))
	tb := crc32.MakeTable(crc32.Castagnoli)
	binary.LittleEndian.PutUint32(out[4:], crc32.Update(crc32.Checksum(hashID[:], tb), tb, b))
}
func actual(f *os.File) int64 {
	st, e := f.Stat()
	if e != nil {
		panic(e)
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func offsets(p, n int64) (d, t int64) {
	s, u := p/n, p%n
	span := n*pg + block
	return s*span + u*pg, s*span + n*pg + u*8
}
func write(f *os.File, b []byte, off int64) {
	if n, e := f.WriteAt(b, off); e != nil || n != len(b) {
		panic("short write")
	}
}
func read(f *os.File, b []byte, off int64) {
	if n, e := f.ReadAt(b, off); e != nil || n != len(b) {
		panic("short read")
	}
}
func lane(root, family string, trace []access, n int64) {
	d, e := os.MkdirTemp(root, "slab-reclaim-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(d)
	var fs syscall.Statfs_t
	if e = syscall.Statfs(d, &fs); e != nil || fs.Type != 0xef53 {
		panic("ext4 required")
	}
	children := map[int]*os.File{}
	started := map[int]int64{}
	cold := map[int]map[int64]bool{}
	all := map[access]bool{}
	for _, a := range trace {
		all[a] = true
	}
	var keys []access
	for a := range all {
		keys = append(keys, a)
	}
	slices.SortFunc(keys, func(a, b access) int {
		if a.o != b.o {
			return a.o - b.o
		}
		if a.p < b.p {
			return -1
		}
		if a.p > b.p {
			return 1
		}
		return 0
	})
	var checksum [8]byte
	data := make([]byte, pg)
	for _, a := range keys {
		if children[a.o] == nil {
			f, e := os.Create(filepath.Join(d, fmt.Sprint(a.o)))
			if e != nil {
				panic(e)
			}
			children[a.o] = f
			started[a.o] = a.p / n
			cold[a.o] = map[int64]bool{}
		}
		x, y := offsets(a.p, n)
		binary.LittleEndian.PutUint64(data[:8], uint64(a.o))
		binary.LittleEndian.PutUint64(data[8:16], uint64(a.p))
		tag(data, a.p, checksum[:])
		f := children[a.o]
		write(f, data, x)
		write(f, checksum[:], y)
		if a.p/n != started[a.o] {
			cold[a.o][a.p/n] = true
		}
	}
	var before, after int64
	span := n*pg + block
	for i, f := range children {
		if e = f.Sync(); e != nil {
			panic(e)
		}
		before += actual(f)
		for slab := range cold[i] {
			const keepSizePunchHole = 3
			if e = syscall.Fallocate(int(f.Fd()), keepSizePunchHole, slab*span, span); e != nil {
				panic(e)
			}
		}
		if e = f.Sync(); e != nil {
			panic(e)
		}
		after += actual(f)
		name := f.Name()
		f.Close()
		f, e = os.Open(name)
		if e != nil {
			panic(e)
		}
		children[i] = f
	}
	survived, evicted := 0, 0
	for _, a := range keys {
		x, y := offsets(a.p, n)
		f := children[a.o]
		read(f, data, x)
		read(f, checksum[:], y)
		if cold[a.o][a.p/n] {
			if !bytes.Equal(checksum[:], make([]byte, 8)) || !bytes.Equal(data, make([]byte, pg)) {
				panic("reclaimed slab still looks live")
			}
			evicted++
		} else {
			if binary.LittleEndian.Uint64(data[:8]) != uint64(a.o) || binary.LittleEndian.Uint64(data[8:16]) != uint64(a.p) {
				panic("cache survivor changed")
			}
			var exp [8]byte
			tag(data, a.p, exp[:])
			if !bytes.Equal(exp[:], checksum[:]) {
				panic("survivor tag changed")
			}
			survived++
		}
	}
	for _, f := range children {
		f.Close()
	}
	fmt.Printf("LR661 row family=%s slab_pages=%d objects=%d initial_pages=%d hot_pages=%d cold_pages=%d allocated_before=%d allocated_after=%d\n", family, n, len(children), len(keys), survived, evicted, before, after)
}
func main() {
	f, e := os.Open(os.Args[2])
	if e != nil {
		panic(e)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	row := regexp.MustCompile(`LR649 span family=(\w+) object=(\d+) bundle=\w+ lo=(\d+) hi=(\d+)`)
	traces := map[string][]access{}
	for scanner.Scan() {
		m := row.FindStringSubmatch(scanner.Text())
		if m == nil {
			continue
		}
		o, _ := strconv.Atoi(m[2])
		lo, _ := strconv.ParseInt(m[3], 10, 64)
		hi, _ := strconv.ParseInt(m[4], 10, 64)
		// Neighboring positions are constructed from real render intervals.
		// These are not signed production access traces.
		p := (lo + (hi-lo)/2) / pg
		for j := int64(0); j < 4; j++ {
			traces[m[1]] = append(traces[m[1]], access{o, p + j})
		}
	}
	if e = scanner.Err(); e != nil || len(traces) != 2 {
		panic("release extents missing")
	}
	for _, fam := range []string{"curl", "zstd"} {
		for _, n := range []int64{64, 256, 512} {
			lane(os.Args[1], fam, traces[fam], n)
		}
	}
}
