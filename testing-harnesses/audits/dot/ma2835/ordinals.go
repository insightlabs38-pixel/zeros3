package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const group = 32

var le = binary.LittleEndian

type row struct {
	anchor          uint64
	off             uint64
	stored, logical uint32
	codec           byte
}

func u24(p []byte) uint32    { return uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 }
func w24(p []byte, v uint32) { p[0], p[1], p[2] = byte(v), byte(v>>8), byte(v>>16) }

func stock(p []byte, i int) row {
	r := p[i*52:][:52]
	return row{le.Uint64(r), le.Uint64(r[32:]), le.Uint32(r[40:]), le.Uint32(r[44:]), r[48]}
}
func fixed(p []byte, i int) row {
	r := p[i*43:][:43]
	return row{le.Uint64(r), uint64(le.Uint32(r[32:])), u24(r[36:]), u24(r[39:]), r[42]}
}

type anchorIndex struct {
	data []byte
	n    int
	rh   uint64
}

func (x anchorIndex) at(i int) row {
	start, k := i/group, i%group
	n := min(group, x.n-start*group)
	b := x.data[start*(8+39*group):]
	v := b[8+3*n+36*k:][:36]
	o := le.Uint64(b)
	for j := 0; j < k; j++ {
		o += uint64(u24(b[8+3*j:])) + x.rh
	}
	return row{le.Uint64(v), o, u24(b[8+3*k:]), u24(v[32:]), v[35]}
}
func encode(p []byte, n int, rh uint64) ([]byte, anchorIndex) {
	f := make([]byte, n*43)
	a := anchorIndex{data: make([]byte, 0, 39*n+8*((n+group-1)/group)), n: n, rh: rh}
	for off := 0; off < n; off += group {
		count := min(group, n-off)
		start := len(a.data)
		a.data = append(a.data, make([]byte, 8+39*count)...)
		block := a.data[start:]
		le.PutUint64(block, stock(p, off).off)
		for k := 0; k < count; k++ {
			i := off + k
			raw := p[i*52:][:52]
			r := stock(p, i)
			if r.off >= 1<<32 || r.stored >= 1<<24 || r.logical >= 1<<24 {
				panic("width guard")
			}
			fr := f[43*i:][:43]
			copy(fr, raw[:32])
			le.PutUint32(fr[32:], uint32(r.off))
			w24(fr[36:], r.stored)
			w24(fr[39:], r.logical)
			fr[42] = r.codec
			v := block[8+3*count+36*k:][:36]
			copy(v, raw[:32])
			w24(v[32:], r.logical)
			v[35] = r.codec
			w24(block[8+3*k:], r.stored)
		}
	}
	for i := 0; i < n; i++ {
		r := stock(p, i)
		if r != fixed(f, i) || r != a.at(i) {
			panic("row differs")
		}
		fr := f[43*i:][:32]
		start, k := i/group, i%group
		count := min(group, n-start*group)
		av := a.data[start*(8+39*group)+8+3*count+36*k:][:32]
		if !bytes.Equal(p[52*i:][:32], fr) || !bytes.Equal(fr, av) {
			panic("full digest differs")
		}
	}
	return f, a
}
func mix(sum uint64, r row) uint64 {
	return sum ^ (r.anchor + r.off + uint64(r.stored) + uint64(r.logical) + uint64(r.codec))
}
func (x anchorIndex) scan() uint64 {
	var sum uint64
	for off := 0; off < x.n; off += group {
		count := min(group, x.n-off)
		b := x.data[off/group*(8+39*group):]
		o := le.Uint64(b)
		for k := 0; k < count; k++ {
			v := b[8+3*count+36*k:][:36]
			ss := u24(b[8+3*k:])
			sum = mix(sum, row{le.Uint64(v), o, ss, u24(v[32:]), v[35]})
			o += uint64(ss) + x.rh
		}
	}
	return sum
}

type input struct {
	index, fixed []byte
	a            anchorIndex
	hash         string
}

func open(path string) input {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	ft := b[len(b)-64:]
	if string(b[:4]) != "ZSPK" || string(ft[:4]) != "ZSPF" || le.Uint16(b[4:6]) != le.Uint16(ft[4:6]) {
		panic("format")
	}
	version := le.Uint16(b[4:6])
	rh := uint64(44)
	if version == 2 {
		rh = 16
	} else if version != 1 {
		panic("format")
	}
	h := sha256.Sum256(b[:len(b)-64])
	name := fmt.Sprintf("%x", h)
	if name != strings.TrimSuffix(filepath.Base(path), ".pack") || !bytes.Equal(h[:], ft[24:56]) {
		panic("body proof")
	}
	p := b[le.Uint64(ft[16:24]) : len(b)-64]
	n := int(le.Uint64(ft[8:16]))
	table := crc32.MakeTable(crc32.Castagnoli)
	if n*52 != len(p) || crc32.Checksum(p, table) != le.Uint32(ft[56:60]) || crc32.Checksum(ft[:60], table) != le.Uint32(ft[60:64]) {
		panic("index proof")
	}
	f, a := encode(p, n, rh)
	return input{p, f, a, name}
}
func cpuNS() int64 {
	var t syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &t); err != nil {
		panic(err)
	}
	return t.Utime.Nano() + t.Stime.Nano()
}
func main() {
	x := open(os.Args[1])
	arm := os.Args[2]
	shape := os.Args[3]
	pair := os.Args[4]
	n := x.a.n
	const points = 1 << 20
	q := make([]int, points)
	var seed uint64 = 806
	for i := range q {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		q[i] = int(seed % uint64(n))
	}
	runtime.GC()
	cpu0, start := cpuNS(), time.Now()
	var sum uint64
	calls := points
	switch shape {
	case "point":
		switch arm {
		case "stock":
			for _, i := range q {
				sum = mix(sum, stock(x.index, i))
			}
		case "fixed":
			for _, i := range q {
				sum = mix(sum, fixed(x.fixed, i))
			}
		case "anchored":
			for _, i := range q {
				sum = mix(sum, x.a.at(i))
			}
		default:
			panic("arm")
		}
	case "scan":
		passes := max(8, points/n)
		calls = passes * n
		for j := range passes {
			var s uint64
			switch arm {
			case "stock":
				for i := 0; i < n; i++ {
					s = mix(s, stock(x.index, i))
				}
			case "fixed":
				for i := 0; i < n; i++ {
					s = mix(s, fixed(x.fixed, i))
				}
			case "anchored":
				s = x.a.scan()
			default:
				panic("arm")
			}
			sum += s ^ uint64(j)
		}
	default:
		panic("shape")
	}
	fmt.Printf("MA2835 rows=%d shape=%s arm=%s pair=%s pack=%s calls=%d cpu=%d ns=%d exact=%s\n", n, shape, arm, pair, x.hash, calls, cpuNS()-cpu0, time.Since(start).Nanoseconds(), strconv.FormatUint(sum, 16))
}
