package main

import (
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

type row struct {
	id    uint64
	label uint32
}
type run struct {
	lo, hi uint64
	label  uint32
}
type block struct {
	first, last uint64
	rows        []row
	runs        []run
}
type index struct {
	blocks []block
	open   []row
}
type cursor struct{ block, row int }

const span = 256

func (x *index) append(v row) {
	if len(x.open) == span {
		x.seal()
	}
	if x.open == nil {
		x.open = make([]row, 0, span)
	}
	x.open = append(x.open, v)
}
func (x *index) seal() {
	if len(x.open) == 0 {
		return
	}
	r := x.open
	n := 1
	for i := 1; i < len(r); i++ {
		if r[i-1].id == ^uint64(0) || r[i].id != r[i-1].id+1 || r[i].label != r[i-1].label {
			n++
		}
	}
	p := block{first: r[0].id, last: r[len(r)-1].id}
	if n*24 < len(r)*16 {
		p.runs = make([]run, 0, n)
		a := r[0]
		b := a
		for _, v := range r[1:] {
			if b.id != ^uint64(0) && v.id == b.id+1 && v.label == b.label {
				b = v
				continue
			}
			p.runs = append(p.runs, run{a.id, b.id, a.label})
			a, b = v, v
		}
		p.runs = append(p.runs, run{a.id, b.id, a.label})
	} else {
		p.rows = make([]row, len(r))
		copy(p.rows, r)
	}
	x.blocks = append(x.blocks, p)
	x.open = x.open[:0]
}
func lowerBlock(b []block, id uint64) int {
	i, _ := slices.BinarySearchFunc(b, id, func(v block, k uint64) int {
		if v.last < k {
			return -1
		}
		return 1
	})
	return i
}
func (x *index) find(id uint64) (uint32, bool) {
	i := lowerBlock(x.blocks, id)
	if i == len(x.blocks) {
		j, ok := slices.BinarySearchFunc(x.open, id, func(v row, k uint64) int {
			if v.id < k {
				return -1
			}
			if v.id > k {
				return 1
			}
			return 0
		})
		if ok {
			return x.open[j].label, true
		}
		return 0, false
	}
	p := x.blocks[i]
	if id < p.first {
		return 0, false
	}
	if len(p.runs) > 0 {
		j, _ := slices.BinarySearchFunc(p.runs, id, func(v run, k uint64) int {
			if v.hi < k {
				return -1
			}
			return 1
		})
		if j < len(p.runs) && id >= p.runs[j].lo {
			return p.runs[j].label, true
		}
		return 0, false
	}
	j, ok := slices.BinarySearchFunc(p.rows, id, func(v row, k uint64) int {
		if v.id < k {
			return -1
		}
		if v.id > k {
			return 1
		}
		return 0
	})
	if ok {
		return p.rows[j].label, true
	}
	return 0, false
}
func (x *index) seek(id uint64, c *cursor) (uint32, bool) {
	for c.block < len(x.blocks) && x.blocks[c.block].last < id {
		c.block++
		c.row = 0
	}
	if c.block == len(x.blocks) {
		for c.row < len(x.open) && x.open[c.row].id < id {
			c.row++
		}
		if c.row < len(x.open) && x.open[c.row].id == id {
			return x.open[c.row].label, true
		}
		return 0, false
	}
	p := x.blocks[c.block]
	if id < p.first {
		return 0, false
	}
	if len(p.runs) > 0 {
		for c.row < len(p.runs) && p.runs[c.row].hi < id {
			c.row++
		}
		if c.row < len(p.runs) && p.runs[c.row].lo <= id {
			return p.runs[c.row].label, true
		}
		return 0, false
	}
	for c.row < len(p.rows) && p.rows[c.row].id < id {
		c.row++
	}
	if c.row < len(p.rows) && p.rows[c.row].id == id {
		return p.rows[c.row].label, true
	}
	return 0, false
}
func (x *index) bytes() (uint64, int, int) {
	n := uint64(cap(x.blocks))*uint64(unsafe.Sizeof(block{})) + uint64(cap(x.open))*uint64(unsafe.Sizeof(row{}))
	a, b := 0, 0
	for _, p := range x.blocks {
		n += uint64(cap(p.rows))*uint64(unsafe.Sizeof(row{})) + uint64(cap(p.runs))*uint64(unsafe.Sizeof(run{}))
		a += len(p.rows)
		b += len(p.runs)
	}
	return n, a, b
}
func graphRows(p string) []row {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	s := bufio.NewScanner(z)
	m := make([]bool, 2_100_000)
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		fs := strings.Fields(v)
		for _, a := range fs[:2] {
			n, e := strconv.ParseUint(a, 10, 32)
			if e != nil || n >= uint64(len(m)) {
				panic("id bound")
			}
			m[n] = true
		}
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	var r []row
	for i, v := range m {
		if v {
			r = append(r, row{uint64(i), 0})
		}
	}
	return r
}
func countries(p string) []row {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	all, e := r.ReadAll()
	if e != nil {
		panic(e)
	}
	m := map[string]uint32{}
	out := []row{}
	for _, v := range all {
		id, e := strconv.ParseUint(v[0], 10, 64)
		if e != nil {
			panic(e)
		}
		l, ok := m[v[3]]
		if !ok {
			l = uint32(len(m))
			m[v[3]] = l
		}
		out = append(out, row{id, l})
	}
	slices.SortFunc(out, func(a, b row) int {
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	return out
}
func mem(fn func()) (uint64, int64) {
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	st := time.Now()
	fn()
	ns := time.Since(st).Nanoseconds()
	runtime.ReadMemStats(&b)
	return b.TotalAlloc - a.TotalAlloc, ns
}
func measure(name string, rows []row) {
	var baseline []row
	var x index
	a, an := mem(func() {
		for _, v := range rows {
			baseline = append(baseline, v)
		}
	})
	b, bn := mem(func() {
		for _, v := range rows {
			x.append(v)
		}
	}) // unsealed tail same as native design
	retained, lits, runs := x.bytes()
	rng := rand.New(rand.NewPCG(5577, 260))
	q := make([]uint64, 100000)
	for i := range q {
		q[i] = uint64(rng.Int64N(int64(rows[len(rows)-1].id + 1)))
	}
	get := func(id uint64) (uint32, bool) {
		i, ok := slices.BinarySearchFunc(baseline, id, func(v row, k uint64) int {
			if v.id < k {
				return -1
			}
			if v.id > k {
				return 1
			}
			return 0
		})
		if ok {
			return baseline[i].label, true
		}
		return 0, false
	}
	st := time.Now()
	var d1, d2 uint64
	for _, id := range q {
		v, ok := get(id)
		if ok {
			d1 += uint64(v) + 1
		}
	}
	p1 := time.Since(st).Nanoseconds()
	st = time.Now()
	for _, id := range q {
		v, ok := x.find(id)
		if ok {
			d2 += uint64(v) + 1
		}
	}
	p2 := time.Since(st).Nanoseconds()
	if d1 != d2 {
		panic("point checksum")
	}
	for _, id := range q {
		a, ok := get(id)
		b, ok2 := x.find(id)
		if a != b || ok != ok2 {
			panic("point identity")
		}
	}
	var c cursor
	st = time.Now()
	var oldAt int
	for _, v := range rows {
		for oldAt < len(baseline) && baseline[oldAt].id < v.id {
			oldAt++
		}
		if oldAt >= len(baseline) || baseline[oldAt] != v {
			panic("old scan")
		}
	}
	s1 := time.Since(st).Nanoseconds()
	st = time.Now()
	for _, v := range rows {
		b, ok := x.seek(v.id, &c)
		if !ok || b != v.label {
			panic("sequential exact")
		}
	}
	s2 := time.Since(st).Nanoseconds()
	c = cursor{}
	for i := uint64(0); i <= rows[len(rows)-1].id; i++ {
		a, ok := get(i)
		b, ok2 := x.seek(i, &c)
		if a != b || ok != ok2 {
			panic("sequential gaps exact")
		}
	}
	fmt.Printf("%s rows%d retainedOld%d retainedBlock%d literals%d runs%d oldAlloc%d blockAlloc%d oldBuildNs%d blockBuildNs%d oldPointNs%d blockPointNs%d oldSeekNs%d blockSeekNs%d exact=yes\n", name, len(rows), cap(baseline)*int(unsafe.Sizeof(row{})), retained, lits, runs, a, b, an, bn, p1, p2, s1, s2)
}
func main() {
	for _, p := range os.Args[1:] {
		if strings.HasSuffix(p, ".dat") {
			measure("actual-airport-country", countries(p))
		} else {
			measure(p, graphRows(p))
		}
	}
	var worst []row
	for i := 0; i < 1_000_000; i++ {
		worst = append(worst, row{uint64(i * 2), uint32(i % 7)})
	}
	measure("synthetic_alternating_control", worst)
}
