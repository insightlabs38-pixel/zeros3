package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

type virtualRange2809 struct {
	name   string
	off, n int64
}
type read2809 struct {
	b  []byte
	at int
}

func (r *read2809) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.b)-r.at {
		return nil, fmt.Errorf("descriptor extent")
	}
	b := r.b[r.at : r.at+n]
	r.at += n
	return b, nil
}
func (r *read2809) u() (uint64, error) {
	v, n := binary.Uvarint(r.b[r.at:])
	if n <= 0 {
		return 0, fmt.Errorf("descriptor integer")
	}
	r.at += n
	return v, nil
}
func unzig2809(x uint64) int64 { return int64(x>>1) ^ -int64(x&1) }
func key2809(i int) string     { return fmt.Sprintf("%d.%d.%d", i/55, i%55/11, i%11) }
func ord2809(k string) (int, error) {
	p := strings.Split(k, ".")
	if len(p) != 3 {
		return 0, fmt.Errorf("chunk key")
	}
	var x [3]int
	for i := range x {
		n, e := strconv.Atoi(p[i])
		if e != nil {
			return 0, e
		}
		x[i] = n
	}
	if x[0] < 0 || x[0] >= 365 || x[1] < 0 || x[1] >= 5 || x[2] < 0 || x[2] >= 11 {
		return 0, fmt.Errorf("grid bound")
	}
	return x[0]*55 + x[1]*11 + x[2], nil
}
func decodeView2809(b []byte, actual map[string][]byte) ([]virtualRange2809, error) {
	r := read2809{b: b}
	m, e := r.take(4)
	if e != nil || string(m) != "ZVR1" {
		return nil, fmt.Errorf("descriptor magic")
	}
	n, e := r.u()
	if e != nil || n > uint64(len(b)) {
		return nil, fmt.Errorf("metadata length")
	}
	if _, e = r.take(int(n)); e != nil {
		return nil, e
	}
	ns, e := r.u()
	if e != nil || ns != 4 {
		return nil, fmt.Errorf("source count")
	}
	names := make([]string, ns)
	for i := range names {
		n, e := r.u()
		if e != nil || n > 256 {
			return nil, fmt.Errorf("source label")
		}
		s, e := r.take(int(n))
		if e != nil {
			return nil, e
		}
		names[i] = string(s)
		data, ok := actual[names[i]]
		if !ok {
			return nil, fmt.Errorf("unbound source")
		}
		h, e := r.take(32)
		if e != nil || [32]byte(h) != sha256.Sum256(data) {
			return nil, fmt.Errorf("source identity")
		}
		n, e = r.u()
		if e != nil || n != uint64(len(data)) {
			return nil, fmt.Errorf("source size")
		}
	}
	n, e = r.u()
	if e != nil || n != 20075 {
		return nil, fmt.Errorf("grid count")
	}
	stride, e := r.u()
	if e != nil || stride != 256 {
		return nil, fmt.Errorf("stride")
	}
	pages, e := r.u()
	if e != nil || pages != 79 {
		return nil, fmt.Errorf("page count")
	}
	type page struct {
		off, n, rows int
		h            [32]byte
	}
	ps := make([]page, pages)
	end := 0
	for i := range ps {
		p, e := r.take(48)
		if e != nil {
			return nil, e
		}
		off := binary.LittleEndian.Uint64(p)
		n := binary.LittleEndian.Uint32(p[8:])
		k := binary.LittleEndian.Uint32(p[12:])
		if off != uint64(end) || uint64(n) > uint64(len(b)-end) || int(k) != min(256, 20075-i*256) {
			return nil, fmt.Errorf("page geometry")
		}
		ps[i] = page{int(off), int(n), int(k), [32]byte(p[16:])}
		end += int(n)
	}
	if len(b)-r.at != end {
		return nil, fmt.Errorf("descriptor length")
	}
	out := make([]virtualRange2809, 0, 20075)
	for _, p := range ps {
		raw := b[r.at+p.off : r.at+p.off+p.n]
		if sha256.Sum256(raw) != p.h {
			return nil, fmt.Errorf("page digest")
		}
		q := read2809{b: raw}
		prev := make([]int64, len(names))
		count := 0
		for q.at < len(raw) {
			sid, e := q.u()
			if e != nil || sid >= uint64(len(names)) {
				return nil, fmt.Errorf("source ordinal")
			}
			run, e := q.u()
			if e != nil || run == 0 || run > uint64(p.rows-count) {
				return nil, fmt.Errorf("run length")
			}
			for j := uint64(0); j < run; j++ {
				d, e := q.u()
				if e != nil {
					return nil, e
				}
				off := prev[sid] + unzig2809(d)
				n, e := q.u()
				size := int64(len(actual[names[sid]]))
				if e != nil || off < 0 || off > size || n == 0 || n > uint64(size-off) {
					return nil, fmt.Errorf("source range")
				}
				prev[sid] = off
				out = append(out, virtualRange2809{names[sid], off, int64(n)})
				count++
			}
		}
		if count != p.rows {
			return nil, fmt.Errorf("page count")
		}
	}
	return out, nil
}
