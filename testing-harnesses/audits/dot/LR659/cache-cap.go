package main

import (
	"bufio"
	"bytes"
	"container/list"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
)

const pg = 16 << 10
const block = 4 << 10

type access struct {
	o int
	p int64
}
type file struct {
	id    int
	f     *os.File
	n     int64
	pos   *list.Element
	pages map[int64]bool
	alloc map[int64]bool
}

var tab = crc32.MakeTable(crc32.Castagnoli)

func positions(idx int64, slab bool) (int64, int64) {
	if !slab {
		return idx * (pg + 8), idx*(pg+8) + pg
	}
	const span = 512*pg + block
	q, r := idx/512, idx%512
	return q*span + r*pg, q*span + 512*pg + r*8
}
func physical(f *os.File) int64 {
	s, e := f.Stat()
	if e != nil {
		panic(e)
	}
	return s.Sys().(*syscall.Stat_t).Blocks * 512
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
func checksum(idx int64, b []byte, out []byte) {
	var id [8]byte
	binary.LittleEndian.PutUint64(id[:], uint64(idx))
	copy(out, []byte("ZRCP"))
	binary.LittleEndian.PutUint32(out[4:], crc32.Update(crc32.Checksum(id[:], tab), tab, b))
}
func encode(a access, b []byte) {
	binary.LittleEndian.PutUint64(b[0:8], uint64(a.o))
	binary.LittleEndian.PutUint64(b[8:16], uint64(a.p))
}
func lane(root, name string, trace []access, cap int64, slab bool) {
	dst, e := os.MkdirTemp(root, "native-cache-cap-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(dst)
	var fs syscall.Statfs_t
	if e = syscall.Statfs(dst, &fs); e != nil || fs.Type != 0xef53 {
		panic("ext4 required")
	}
	count := map[int]*file{}
	order := list.New()
	var charged, peak int64
	hit, miss, evict := 0, 0, 0
	b := make([]byte, pg+8)
	ref := make([]byte, len(b))
	path := func(a int) string { return filepath.Join(dst, fmt.Sprintf("%04d.cache", a)) }
	take := func(keep *file) bool {
		candidate := order.Back()
		if candidate != nil && candidate.Value.(*file) == keep {
			candidate = candidate.Prev()
		}
		if candidate == nil {
			return false
		}
		f := candidate.Value.(*file)
		f.f.Close()
		if err := os.Remove(path(f.id)); err != nil {
			panic(err)
		}
		charged -= f.n
		evict++
		delete(count, f.id)
		order.Remove(candidate)
		return true
	}
	verify := func(f *file, a access) {
		data, tag := positions(a.p, slab)
		if slab {
			read(f.f, ref[:pg], data)
			read(f.f, ref[pg:], tag)
		} else {
			read(f.f, ref, data)
		}
		encode(a, b)
		checksum(a.p, b[:pg], b[pg:])
		if !bytes.Equal(b, ref) {
			panic("data or page proof not exact")
		}
	}
	for _, a := range trace {
		f := count[a.o]
		if f != nil && f.pages[a.p] {
			hit++
			order.MoveToFront(f.pos)
			verify(f, a)
			continue
		}
		miss++
		if f == nil {
			cf, e := os.Create(path(a.o))
			if e != nil {
				panic(e)
			}
			f = &file{id: a.o, f: cf, pages: map[int64]bool{}, alloc: map[int64]bool{}}
			count[a.o] = f
			f.pos = order.PushFront(f)
		}
		order.MoveToFront(f.pos)
		data, tag := positions(a.p, slab)
		var novel []int64
		for p := data / block; p <= (data+pg-1)/block; p++ {
			if !f.alloc[p] {
				novel = append(novel, p)
			}
		}
		ta := tag / block
		if ta > (data+pg-1)/block || ta < data/block {
			if !f.alloc[ta] {
				novel = append(novel, ta)
			}
		}
		for charged+int64(len(novel))*block > cap {
			if !take(f) {
				panic("fixture would not fit current object")
			}
		}
		encode(a, b)
		checksum(a.p, b[:pg], b[pg:])
		if slab {
			write(f.f, b[:pg], data)
			write(f.f, b[pg:], tag)
		} else {
			write(f.f, b, data)
		}
		for _, p := range novel {
			f.alloc[p] = true
		}
		f.pages[a.p] = true
		size := physical(f.f)
		charged += size - f.n
		f.n = size
		peak = max(peak, charged)
		for charged > cap {
			if !take(f) {
				panic("extent overhead exceeds single object cap")
			}
		}
	}
	var after int64
	for _, f := range count {
		if e = f.f.Sync(); e != nil {
			panic(e)
		}
		f.f.Close()
		f.f, e = os.Open(path(f.id))
		if e != nil {
			panic(e)
		}
		for p := range f.pages {
			verify(f, access{f.id, p})
		}
		after += physical(f.f)
		f.f.Close()
	}
	fmt.Printf("LR659 row trace=%s slab=%t cap=%d hits=%d misses=%d evictions=%d peak_pre_cleanup=%d final_physical=%d\n", name, slab, cap, hit, miss, evict, peak, after)
}
func main() {
	f, e := os.Open(os.Args[2])
	if e != nil {
		panic(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	row := regexp.MustCompile(`LR649 span family=(\w+) object=(\d+) bundle=\w+ lo=(\d+) hi=(\d+)`)
	ts := map[string][]access{}
	for s.Scan() {
		m := row.FindStringSubmatch(s.Text())
		if m == nil {
			continue
		}
		o, _ := strconv.Atoi(m[2])
		lo, _ := strconv.ParseInt(m[3], 10, 64)
		hi, _ := strconv.ParseInt(m[4], 10, 64)
		ts[m[1]] = append(ts[m[1]], access{o, (lo + (hi-lo)/2) / pg})
	}
	if e = s.Err(); e != nil || len(ts) != 2 {
		panic("release extents required")
	}
	for _, f := range []string{"curl", "zstd"} {
		var trace []access
		for range 5 {
			for g := range 4 {
				for _, a := range ts[f] {
					trace = append(trace, access{g*32 + a.o, a.p})
				}
			}
		}
		for _, limit := range []int64{1 << 20, 1536 << 10, 2 << 20} {
			for _, slab := range []bool{false, true} {
				lane(os.Args[1], f, trace, limit, slab)
			}
		}
	}
}
