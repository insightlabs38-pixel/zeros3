package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"syscall"
	"time"
)

const page = 16 << 10

var cacheCRC = crc32.MakeTable(crc32.Castagnoli)

type touch struct {
	obj int
	idx int64
}
type cacheFile struct {
	raw, tags *os.File
	base      int64
	want      map[int64][16]byte
	got       []byte
}

func key(i int) string { return fmt.Sprintf("o-%03d", i) }
func bytesOnDisk(f *os.File) int64 {
	st, e := f.Stat()
	if e != nil {
		panic(e)
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func tag(dst, p []byte, idx int64) {
	copy(dst, []byte{'Z', 'R', 'C', 'P'})
	var index [8]byte
	binary.LittleEndian.PutUint64(index[:], uint64(idx))
	binary.LittleEndian.PutUint32(dst[4:], crc32.Update(crc32.Checksum(index[:], cacheCRC), cacheCRC, p))
}

// Fixed slab offsets need neither a second descriptor nor an object length.
func slabOffsets(idx int64) (at, tagAt int64) {
	const slots = 512
	const span = int64(slots*page + 4096)
	slab, u := idx/slots, idx%slots
	return slab*span + u*page, slab*span + slots*page + 8*u
}

func lane(root, name string, touches []touch, layout string) {
	d, e := os.MkdirTemp(root, "cache-layout-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(d)
	var st syscall.Statfs_t
	if e = syscall.Statfs(d, &st); e != nil || st.Type != 0xef53 {
		panic(fmt.Sprintf("ext4 required: %x %v", st.Type, e))
	}
	files := map[int]*cacheFile{}
	var maxIdx = map[int]int64{}
	for _, a := range touches {
		maxIdx[a.obj] = max(maxIdx[a.obj], a.idx)
	}
	split := layout == "split"
	prefix := layout == "aligned-prefix"
	for _, a := range touches {
		if files[a.obj] != nil {
			continue
		}
		f, e := os.Create(filepath.Join(d, key(a.obj)+".data"))
		if e != nil {
			panic(e)
		}
		files[a.obj] = &cacheFile{raw: f, want: map[int64][16]byte{}, got: make([]byte, page+8), base: ((maxIdx[a.obj]+1)*8 + 4095) &^ 4095}
		if split {
			t, e := os.Create(filepath.Join(d, key(a.obj)+".tag"))
			if e != nil {
				panic(e)
			}
			files[a.obj].tags = t
		}
	}
	put := func(f *os.File, p []byte, pos int64) {
		if n, e := f.WriteAt(p, pos); e != nil || n != len(p) {
			panic(fmt.Sprintf("write %d %v", n, e))
		}
	}
	get := func(f *os.File, p []byte, pos int64) {
		if n, e := f.ReadAt(p, pos); e != nil || n != len(p) {
			panic(fmt.Sprintf("read %d %v", n, e))
		}
	}
	buf := make([]byte, page+8)
	data := buf[:page]
	trailer := buf[page:]
	for i := range page {
		data[i] = byte(i * 17)
	}
	start := time.Now()
	for _, a := range touches {
		f := files[a.obj]
		binary.LittleEndian.PutUint64(data[0:8], uint64(a.obj))
		binary.LittleEndian.PutUint64(data[8:16], uint64(a.idx))
		f.want[a.idx] = [16]byte(data[:16])
		tag(trailer, data, a.idx)
		switch layout {
		case "split":
			put(f.raw, data, a.idx*page)
			put(f.tags, trailer, a.idx*8)
		case "aligned-prefix":
			put(f.raw, data, f.base+a.idx*page)
			put(f.raw, trailer, a.idx*8)
		case "aligned-slab", "slab-tag-cache":
			at, ta := slabOffsets(a.idx)
			put(f.raw, data, at)
			put(f.raw, trailer, ta)
		default:
			put(f.raw, buf, a.idx*(page+8))
		}
	}
	took := time.Since(start)
	var alloc, rd int64
	for _, f := range files {
		if e = f.raw.Sync(); e != nil {
			panic(e)
		}
		alloc += bytesOnDisk(f.raw)
		if split {
			if e = f.tags.Sync(); e != nil {
				panic(e)
			}
			alloc += bytesOnDisk(f.tags)
		}
	}
	for _, f := range files {
		dataPath := f.raw.Name()
		f.raw.Close()
		f.raw, e = os.Open(dataPath)
		if e != nil {
			panic(e)
		}
		if split {
			tagPath := f.tags.Name()
			f.tags.Close()
			f.tags, e = os.Open(tagPath)
			if e != nil {
				panic(e)
			}
		}
	}
	if prefix {
		for _, f := range files {
			if f.base < 4096 || f.base%4096 != 0 {
				panic("unaligned tag base")
			}
		}
	}
	type cacheKey struct {
		object   int
		tagBlock int64
	}
	tagsCache := map[cacheKey][]byte{}
	var fifo []cacheKey
	var tagReads int
	const tagCap = 64
	read := func(f *cacheFile, a touch) {
		switch layout {
		case "split":
			get(f.raw, f.got[:page], a.idx*page)
			get(f.tags, f.got[page:], a.idx*8)
		case "aligned-prefix":
			get(f.raw, f.got[:page], f.base+a.idx*page)
			get(f.raw, f.got[page:], a.idx*8)
		case "aligned-slab":
			at, ta := slabOffsets(a.idx)
			get(f.raw, f.got[:page], at)
			get(f.raw, f.got[page:], ta)
		case "slab-tag-cache":
			at, ta := slabOffsets(a.idx)
			get(f.raw, f.got[:page], at)
			off := ta &^ 4095
			k := cacheKey{a.obj, off}
			sector := tagsCache[k]
			if sector == nil {
				sector = make([]byte, 4096)
				_, e := f.raw.ReadAt(sector, off)
				if e != nil && e != io.EOF {
					panic(e)
				}
				tagReads++
				if len(fifo) == tagCap {
					delete(tagsCache, fifo[0])
					fifo = fifo[1:]
				}
				tagsCache[k] = sector
				fifo = append(fifo, k)
			}
			copy(f.got[page:], sector[ta-off:ta-off+8])

		default:
			get(f.raw, f.got, a.idx*(page+8))
		}
	}
	for _, a := range touches {
		f := files[a.obj]
		read(f, a)
		want := f.want[a.idx]
		if !bytes.Equal(f.got[:16], want[:]) {
			panic("reader did not return exact identity")
		}
		var expected [8]byte
		tag(expected[:], f.got[:page], a.idx)
		if !bytes.Equal(f.got[page:], expected[:]) {
			panic("exact CRC check failed")
		}
		for i := 16; i < page; i++ {
			if f.got[i] != byte(i*17) {
				panic("body differs")
			}
		}
		rd += page
	}
	clear(tagsCache)
	fifo = nil
	tagReads = 0
	start = time.Now()
	for range 12 {
		for _, a := range touches {
			f := files[a.obj]
			read(f, a)
			var expected [8]byte
			tag(expected[:], f.got[:page], a.idx)
			if !bytes.Equal(f.got[page:], expected[:]) {
				panic("warm cache lost page")
			}
		}
	}
	readWall := time.Since(start) / 12
	for _, f := range files {
		f.raw.Close()
		if split {
			f.tags.Close()
		}
	}
	fmt.Printf("LR660 row shape=%s layout=%s objects=%d pages=%d logical_bytes=%d allocated=%d write_us=%d read_us=%d tag_reads=%d\n", name, layout, len(files), len(touches), rd, alloc, took.Microseconds(), readWall.Microseconds(), tagReads)
}
func main() {
	root, trace := os.Args[1], os.Args[2]
	shapes := map[string][]touch{}
	for i := range 512 {
		shapes["dense"] = append(shapes["dense"], touch{0, int64(i)})
		shapes["sparse-in-object"] = append(shapes["sparse-in-object"], touch{0, int64(i) * 13})
	}
	for i := range 128 {
		shapes["one-per-object"] = append(shapes["one-per-object"], touch{i, int64(i) * 13})
	}
	f, e := os.Open(trace)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	row := regexp.MustCompile(`LR649 span family=(\w+) object=(\d+) bundle=\w+ lo=(\d+) hi=(\d+)`)
	for sc.Scan() {
		m := row.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		i, _ := strconv.Atoi(m[2])
		a, _ := strconv.ParseInt(m[3], 10, 64)
		b, _ := strconv.ParseInt(m[4], 10, 64)
		s := m[1] + "-member-midpoint"
		shapes[s] = append(shapes[s], touch{i, (a + (b-a)/2) / page})
	}
	if e = sc.Err(); e != nil || len(shapes) != 5 {
		panic("missing traced release geometries")
	}
	var names []string
	for n := range shapes {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		touches := shapes[n]
		for r := range 3 {
			for i := range 3 {
				alt := []string{"stride", "aligned-slab", "slab-tag-cache"}[(r+i)%3]
				lane(root, n, touches, alt)
			}
		}
	}
}
