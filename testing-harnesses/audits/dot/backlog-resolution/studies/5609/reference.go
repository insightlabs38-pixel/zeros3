package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
)

type item struct {
	k  string
	at uint64
}
type fileRun struct {
	f     *os.File
	r     *bufio.Reader
	v     item
	which int
}
type queue []*fileRun

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	a, b := q[i].v, q[j].v
	if a.k != b.k {
		return a.k < b.k
	}
	return a.at < b.at
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(*fileRun)) }
func (q *queue) Pop() any     { old := *q; i := len(old) - 1; x := old[i]; *q = old[:i]; return x }
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func read(r io.Reader) (string, error) {
	var b [4]byte
	_, e := io.ReadFull(r, b[:])
	if e != nil {
		return "", e
	}
	n := binary.BigEndian.Uint32(b[:])
	if n == 0 || n > 1<<24 {
		panic("record size")
	}
	z := make([]byte, n)
	_, e = io.ReadFull(r, z)
	return string(z), e
}
func put(w io.Writer, k string) {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(len(k)))
	_, e := w.Write(b[:])
	must(e)
	_, e = io.WriteString(w, k)
	must(e)
}
func num(w io.Writer, x uint64) {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], x)
	_, e := w.Write(b[:])
	must(e)
}
func getnum(r io.Reader) uint64 {
	var b [8]byte
	_, e := io.ReadFull(r, b[:])
	must(e)
	return binary.BigEndian.Uint64(b[:])
}
func source(p string) *os.File { f, e := os.Open(p); must(e); return f }
func mem() uint64              { var s runtime.MemStats; runtime.ReadMemStats(&s); return s.HeapAlloc }
func readRun(x *fileRun) bool {
	k, e := read(x.r)
	if e == io.EOF {
		return false
	}
	must(e)
	x.v = item{k, getnum(x.r)}
	return true
}
func same(h hash.Hash, k string) { put(h, k) }
func baseline(p string) ([32]byte, [32]byte, uint64, uint64) {
	f := source(p)
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	d := map[string]uint64{}
	var items, id uint64
	dig, ord := sha256.New(), sha256.New()
	for {
		v, e := read(r)
		if e == io.EOF {
			break
		}
		must(e)
		n, ok := d[v]
		if !ok {
			id++
			n = id
			d[v] = n
			same(dig, v)
		}
		num(ord, n)
		items++
	}
	var a, b [32]byte
	copy(a[:], dig.Sum(nil))
	copy(b[:], ord.Sum(nil))
	return a, b, id, items
}
func external(p, dir string, budget int64) ([32]byte, [32]byte, uint64, uint64, int64, uint64) {
	f := source(p)
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	var runs []string
	var all uint64
	var spill int64
	var peak uint64
	for {
		var data []item
		var used int64
		done := false
		for used < budget {
			v, e := read(r)
			if e == io.EOF {
				done = true
				break
			}
			must(e)
			data = append(data, item{v, all})
			all++
			used += int64(len(v) + 48)
		}
		if len(data) > 0 {
			peak = max(peak, mem())
			slices.SortFunc(data, func(a, b item) int {
				if a.k < b.k {
					return -1
				}
				if a.k > b.k {
					return 1
				}
				if a.at < b.at {
					return -1
				}
				if a.at > b.at {
					return 1
				}
				return 0
			})
			path := filepath.Join(dir, fmt.Sprintf("keys-%05d", len(runs)))
			o, e := os.Create(path)
			must(e)
			w := bufio.NewWriterSize(o, 1<<20)
			for _, v := range data {
				put(w, v.k)
				num(w, v.at)
			}
			must(w.Flush())
			st, e := o.Stat()
			must(e)
			spill += st.Size()
			must(o.Close())
			runs = append(runs, path)
		}
		if done {
			break
		}
	}
	// Bounded merge: at most a single item from each run. ID mapping is written
	// to an owned random-access file by source occurrence ordinal.
	q := queue{}
	for i, p := range runs {
		x := source(p)
		z := &fileRun{f: x, r: bufio.NewReaderSize(x, 64<<10), which: i}
		if readRun(z) {
			q = append(q, z)
		} else {
			x.Close()
		}
	}
	heap.Init(&q)
	const bandSize = uint64(1 << 16)
	nBands := int((all + bandSize - 1) / bandSize)
	// Small sequential files for first occurrence records, separate from occurrence map.
	files := make([]*os.File, nBands)
	writers := make([]*bufio.Writer, nBands)
	for i := range files {
		f, e := os.Create(filepath.Join(dir, fmt.Sprintf("first-%05d", i)))
		must(e)
		files[i] = f
		writers[i] = bufio.NewWriterSize(f, 32<<10)
	}
	mapf, e := os.Create(filepath.Join(dir, "lex-ids"))
	must(e)
	defer mapf.Close()
	must(mapf.Truncate(int64(all) * 8))
	var last string
	var id, count uint64
	var b [8]byte
	for len(q) > 0 {
		x := heap.Pop(&q).(*fileRun)
		v := x.v
		if id == 0 || last != v.k {
			last = v.k
			id++
			w := writers[v.at/bandSize]
			num(w, v.at%bandSize)
			num(w, id)
			put(w, v.k)
		}
		binary.BigEndian.PutUint64(b[:], id)
		_, e = mapf.WriteAt(b[:], int64(v.at)*8)
		must(e)
		count++
		if readRun(x) {
			heap.Push(&q, x)
		} else {
			must(x.f.Close())
		}
	}
	if count != all {
		panic("occurrence count")
	}
	// A compact uint64 lex->encounter mapping, not a variable string-key hash table.
	mapping := make([]uint64, id+1)
	var assigned uint64
	dig := sha256.New()
	for i, f := range files {
		must(writers[i].Flush())
		st, e := f.Stat()
		must(e)
		spill += st.Size()
		_, e = f.Seek(0, 0)
		must(e)
		r := bufio.NewReaderSize(f, 64<<10)
		n := min(bandSize, all-uint64(i)*bandSize)
		slot := make([]item, n)
		for {
			if _, e = r.Peek(1); e == io.EOF {
				break
			} else {
				must(e)
			}
			at, lex := getnum(r), getnum(r)
			k, e := read(r)
			must(e)
			if at >= n || lex == 0 || lex > id || slot[at].at != 0 {
				panic("first occurrence band")
			}
			slot[at] = item{k, lex}
		}
		for _, v := range slot {
			if v.at == 0 {
				continue
			}
			if mapping[v.at] != 0 {
				panic("duplicate term")
			}
			assigned++
			mapping[v.at] = assigned
			same(dig, v.k)
		}
		peak = max(peak, mem())
		must(f.Close())
		must(os.Remove(f.Name()))
	}
	if assigned != id {
		panic("first occurrence dictionary count")
	}
	must(mapf.Sync())
	_, e = mapf.Seek(0, 0)
	must(e)
	ord := sha256.New()
	rr := bufio.NewReaderSize(mapf, 1<<20)
	for i := uint64(0); i < all; i++ {
		lex := getnum(rr)
		if lex == 0 || lex > id || mapping[lex] == 0 {
			panic("mapping range")
		}
		num(ord, mapping[lex])
	}
	peak = max(peak, mem())
	var a, z [32]byte
	copy(a[:], dig.Sum(nil))
	copy(z[:], ord.Sum(nil))
	return a, z, id, all, spill + int64(all)*8, peak
}
func main() {
	p, root := os.Args[1], os.Args[2]
	runtime.GC()
	var s0, s1 runtime.MemStats
	runtime.ReadMemStats(&s0)
	st := time.Now()
	a, b, unique, total := baseline(p)
	runtime.ReadMemStats(&s1)
	fmt.Printf("baseline terms%d unique%d dictSHA%x orderedIDSHA%x heap%d alloc%d ns%d\n", total, unique, a, b, s1.HeapAlloc, s1.TotalAlloc-s0.TotalAlloc, time.Since(st).Nanoseconds())
	for _, budget := range []int64{8 << 20, 32 << 20} {
		runtime.GC()
		runtime.ReadMemStats(&s0)
		dir, e := os.MkdirTemp(root, "rdfsort-")
		must(e)
		st := time.Now()
		x, y, u, t, spill, peak := external(p, dir, budget)
		runtime.ReadMemStats(&s1)
		must(os.RemoveAll(dir))
		if a != x || b != y || u != unique || t != total || !bytes.Equal(a[:], x[:]) {
			panic("dictionary identity")
		}
		fmt.Printf("external budget%d terms%d unique%d dictSHA%x orderedIDSHA%x spill%d observedHeap%d alloc%d ns%d exact=yes\n", budget, t, u, x, y, spill, peak, s1.TotalAlloc-s0.TotalAlloc, time.Since(st).Nanoseconds())
	}
}
