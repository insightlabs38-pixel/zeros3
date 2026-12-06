package main

import (
	"math/bits"
	"sort"
	"unsafe"
)

type lr65Run struct{ off, n, values uint32 }
type lr65Resid struct {
	start   int64
	n       int
	indexes []uint32
	words   []uint64
	rank    []uint32
	values  []byte
	runs    []lr65Run
}
type lr65Prog struct {
	inner   *xdProg
	entries []lr65Resid
}

const (
	lr65List = iota + 1
	lr65Bitmap
	lr65Runs
	lr65Adaptive
)

func lr65Choice(b []byte, kind int) (int, int, int) {
	if len(b) == 0 {
		return 0, 0, 0
	}
	nnz, nrun := 0, 0
	var inside bool
	for _, v := range b {
		if v != 0 {
			nnz++
			if !inside {
				nrun++
				inside = true
			}
		} else {
			inside = false
		}
	}
	best := len(b) - int(unsafe.Sizeof(lr65Resid{})) - 48
	if best < 0 {
		return 0, 0, 0
	}
	sizes := [3]int{5 * nnz, nnz + 12*((len(b)+63)/64), nnz + 12*nrun}
	k := 0
	for j, size := range sizes {
		if (kind == lr65Adaptive || kind == j+1) && size < best {
			best, k = size, j+1
		}
	}
	return k, nnz, nrun
}
func lr65Compile(f xdFrame, ops []xdOp, kind int) *lr65Prog {
	var chosen []uint8
	n := 0
	for i, o := range ops {
		if k, _, _ := lr65Choice(o.res, kind); k != 0 {
			if chosen == nil {
				chosen = make([]uint8, len(ops))
			}
			chosen[i] = uint8(k)
			n++
		}
	}
	if n == 0 {
		return &lr65Prog{inner: xdCompile(f, ops)}
	}
	short := append([]xdOp(nil), ops...)
	out := &lr65Prog{entries: make([]lr65Resid, 0, n)}
	for i, o := range ops {
		if chosen[i] == 0 {
			continue
		}
		kind, nnz, nrun := lr65Choice(o.res, kind)
		tmp := lr65Resid{start: o.tpos, n: len(o.res), values: make([]byte, 0, nnz)}
		switch kind {
		case lr65List:
			tmp.indexes = make([]uint32, 0, nnz)
		case lr65Bitmap:
			w := (len(o.res) + 63) / 64
			tmp.words = make([]uint64, w)
			tmp.rank = make([]uint32, w)
		case lr65Runs:
			tmp.runs = make([]lr65Run, 0, nrun)
		}
		previous := -2
		for j, v := range o.res {
			if v == 0 {
				continue
			}
			switch kind {
			case lr65List:
				tmp.indexes = append(tmp.indexes, uint32(j))
			case lr65Bitmap:
				tmp.words[j>>6] |= uint64(1) << (uint(j) & 63)
			case lr65Runs:
				if previous == j-1 {
					tmp.runs[len(tmp.runs)-1].n++
				} else {
					tmp.runs = append(tmp.runs, lr65Run{uint32(j), 1, uint32(len(tmp.values))})
				}
			}
			previous = j
			tmp.values = append(tmp.values, v)
		}
		if kind == lr65Bitmap {
			v := uint32(0)
			for j, w := range tmp.words {
				tmp.rank[j] = v
				v += uint32(bits.OnesCount64(w))
			}
		}
		short[i].res = nil
		out.entries = append(out.entries, tmp)
	}
	out.inner = xdCompile(f, short)
	return out
}
func (p *lr65Prog) resident() int64 {
	b := p.inner.size() + int64(cap(p.entries))*int64(unsafe.Sizeof(lr65Resid{}))
	if len(p.entries) != 0 {
		b += int64(unsafe.Sizeof(lr65Prog{}))
	}
	for _, r := range p.entries {
		b += int64(4*cap(r.indexes) + 8*cap(r.words) + 4*cap(r.rank) + cap(r.values) + 12*cap(r.runs))
	}
	return b
}
func (r *lr65Resid) apply(out []byte, off int64) {
	l, h := int(max(off, r.start)-r.start), int(min(off+int64(len(out)), r.start+int64(r.n))-r.start)
	if l >= h {
		return
	}
	origin := int(r.start - off)
	switch {
	case len(r.indexes) != 0:
		lo := sort.Search(len(r.indexes), func(i int) bool { return int(r.indexes[i]) >= l })
		for i := lo; i < len(r.indexes) && int(r.indexes[i]) < h; i++ {
			out[origin+int(r.indexes[i])] += r.values[i]
		}
	case len(r.words) != 0:
		for j := l >> 6; j <= (h-1)>>6; j++ {
			w := r.words[j]
			if j == l>>6 {
				w &= ^uint64(0) << (uint(l) & 63)
			}
			if j == (h-1)>>6 && h&63 != 0 {
				w &= (uint64(1) << (uint(h) & 63)) - 1
			}
			if w == 0 {
				continue
			}
			first := uint64(1) << bits.TrailingZeros64(w)
			jv := int(r.rank[j]) + bits.OnesCount64(r.words[j]&(first-1))
			for w != 0 {
				k := bits.TrailingZeros64(w)
				out[origin+j*64+k] += r.values[jv]
				jv++
				w &= w - 1
			}
		}
	case len(r.runs) != 0:
		lo := sort.Search(len(r.runs), func(i int) bool { return int(r.runs[i].off)+int(r.runs[i].n) > l })
		for _, v := range r.runs[lo:] {
			q := int(v.off)
			if q >= h {
				break
			}
			a, z := max(l, q), min(h, q+int(v.n))
			for j := a; j < z; j++ {
				out[origin+j] += r.values[int(v.values)+j-q]
			}
		}
	}
}
func (p *lr65Prog) exec(x *authExecState, bases []authBody, out []byte, off int64) (int, error) {
	n, e := xdExecShared(x, p.inner, bases, out, off)
	if n <= 0 {
		return n, e
	}
	out = out[:n]
	a := sort.Search(len(p.entries), func(i int) bool { r := p.entries[i]; return r.start+int64(r.n) > off })
	for i := a; i < len(p.entries) && p.entries[i].start < off+int64(n); i++ {
		p.entries[i].apply(out, off)
	}
	return n, nil
}
