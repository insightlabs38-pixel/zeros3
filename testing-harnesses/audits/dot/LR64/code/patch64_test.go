package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type lr64Frame struct {
	span     int64
	mode     byte
	program  []byte
	copied   bool
	residual int64
}

func lr64Var(b []byte, x int64) []byte { return binary.AppendUvarint(b, uint64(x)) }
func lr64Index(t *testing.T, base []byte) *dwDcoreIndex {
	i, e := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	return i
}
func lr64Ops(t *testing.T, idx *dwDcoreIndex, view, raw, base []byte, start, end int, normalize bool) []xdOp {
	ops := xdFromDw(idx.Match(view[start:end]))
	pos := int64(start)
	for i := range ops {
		o := &ops[i]
		o.tpos += int64(start)
		if o.n <= 0 || o.tpos != pos || o.n > int64(end)-pos {
			t.Fatal("target geometry", i, *o)
		}
		want := raw[pos : pos+o.n]
		if o.base < 0 {
			o.lit = want
		} else {
			if o.base != 0 || o.off < 0 || o.n > int64(len(base))-o.off {
				t.Fatal("basis geometry", i)
			}
			b := base[o.off : o.off+o.n]
			if !bytes.Equal(want, b) {
				if !normalize {
					t.Fatal("raw matcher proposed unequal bytes")
				}
				o.res = xdResidual(want, b)
			}
		}
		pos += o.n
	}
	if pos != int64(end) {
		t.Fatal("incomplete matcher")
	}
	return ops
}
func lr64FrameOf(ops []xdOp, src, tgt []byte, start int64) lr64Frame {
	f := lr64Frame{span: int64(len(tgt))}
	var res []byte
	for _, o := range ops {
		if o.base >= 0 {
			f.copied = true
		}
		res = append(res, o.res...)
	}
	f.residual = int64(len(res))
	if len(res) == 0 {
		ef := xdEncFrame{tpos: start, span: f.span, ops: ops}
		for _, o := range ops {
			if o.base < 0 {
				ef.prog = lr64Var(append(ef.prog, 0), o.n)
				offset := len(ef.prog)
				ef.prog = append(ef.prog, o.lit...)
				ef.lits = append(ef.lits, [2]int{offset, len(ef.prog)})
			} else {
				ef.prog = lr64Var(lr64Var(lr64Var(append(ef.prog, 1), 0), o.off), o.n)
			}
		}
		xs := [][]byte{src}
		n := func(int) int64 { return int64(len(src)) }
		f.mode, f.program = xdFramePayload(&ef, tgt, xs, xdSrcsAt(xs), n, nil, true, true, true)
		return f
	}
	var head, lits []byte
	var shift int64
	for _, o := range ops {
		if o.base < 0 {
			head = lr64Var(append(head, 0), o.n)
			lits = append(lits, o.lit...)
			continue
		}
		d := o.off - o.tpos - shift
		if o.res != nil {
			head = lr64Var(append(head, 3, 0), int64(uint64(d<<1)^uint64(d>>63)))
		} else if d >= -xdShiftNear && d <= xdShiftNear {
			head = lr64Var(append(head, 2, 0), int64(uint64(d<<1)^uint64(d>>63)))
		} else {
			head = lr64Var(append(head, 1, 0), o.off)
		}
		head = lr64Var(head, o.n)
		shift = o.off - o.tpos
	}
	p := append(lr64Var(nil, int64(len(res))), res...)
	p = append(lr64Var(p, int64(len(lits))), lits...)
	p = append(p, head...)
	f.mode = xdModeResid | xdModeShift | xdModeSplit
	if z := xdDeflate(p, 6); len(z) < len(p) {
		f.mode |= xdModeDeflate
		p = z
	}
	f.program = p
	return f
}
func lr64Assemble(frames []lr64Frame, base, target []byte) []byte {
	b := lr64Var(append([]byte(xdMagic), xdVersionResid), int64(len(target)))
	sh := sha256.Sum256(target)
	b = append(b, sh[:]...)
	declared := false
	for _, f := range frames {
		declared = declared || f.copied
	}
	if declared {
		sh = sha256.Sum256(base)
		b = append(b, 1)
		b = append(b, sh[:]...)
		b = lr64Var(b, int64(len(base)))
	} else {
		b = append(b, 0)
	}
	b = lr64Var(b, int64(len(frames)))
	for _, f := range frames {
		b = lr64Var(append(lr64Var(b, f.span), f.mode), int64(len(f.program)))
	}
	for _, f := range frames {
		b = append(b, f.program...)
	}
	return b
}

type lr64Open struct {
	h          xdHeader
	blob, base []byte
}

func lr64ReadArchive(t *testing.T, blob, base []byte) *lr64Open {
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		t.Fatal(e, more, h.total, len(blob))
	}
	if len(h.bases) > 1 || (len(h.bases) == 1 && (h.bases[0].Size != int64(len(base)) || h.bases[0].SHA != sha256.Sum256(base))) {
		t.Fatal("basis digest")
	}
	return &lr64Open{h, blob, base}
}

type lr64IO struct{ reads, bytes, frames int }

func (a *lr64Open) rangeAt(out []byte, off int64) (lr64IO, error) {
	q := lr64IO{}
	if off < 0 || int64(len(out)) > a.h.size-off {
		return q, io.EOF
	}
	end := off + int64(len(out))
	rd := bytes.NewReader(a.base)
	for i := sort.Search(len(a.h.frames), func(i int) bool { f := a.h.frames[i]; return f.tpos+f.span > off }); i < len(a.h.frames); i++ {
		f := a.h.frames[i]
		if f.tpos >= end {
			break
		}
		q.frames++
		ops, e := xdDecodeFrame(&a.h, i, a.blob[f.poff:f.poff+f.plen])
		if e != nil {
			return q, e
		}
		for _, o := range ops {
			l, r := max(off, o.tpos), min(end, o.tpos+o.n)
			if l >= r {
				continue
			}
			to := out[l-off : r-off]
			offIn := l - o.tpos
			if o.base < 0 {
				copy(to, o.lit[offIn:offIn+int64(len(to))])
				continue
			}
			n, e := rd.ReadAt(to, o.off+offIn)
			q.reads++
			q.bytes += n
			if e != nil || n != len(to) {
				return q, io.ErrUnexpectedEOF
			}
			if o.res != nil {
				for i := range to {
					to[i] += o.res[int(offIn)+i]
				}
			}
		}
	}
	return q, nil
}
func lr64P95(a []int64) int64 {
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	return a[(95*len(a)+99)/100-1]
}
func lr64Sample(t *testing.T, sha, base, target []byte) (int, int, int, int, int64, int64) {
	a := lr64ReadArchive(t, sha, base)
	got := make([]byte, len(target))
	_, e := a.rangeAt(got, 0)
	if e != nil || !bytes.Equal(got, target) || sha256.Sum256(got) != a.h.sha {
		t.Fatal("whole proof", e)
	}
	var sizes, calls, frs, times []int64
	r := rand.New(rand.NewSource(6404))
	scratch := make([]byte, min(4096, len(target)))
	for i := range 257 {
		off := r.Intn(len(target) - len(scratch) + 1)
		if i%11 == 0 {
			off = min(max(0, (i%9)*16384-1800), len(target)-len(scratch))
		}
		start := time.Now()
		q, e := a.rangeAt(scratch, int64(off))
		times = append(times, time.Since(start).Nanoseconds())
		if e != nil || !bytes.Equal(scratch, target[off:off+len(scratch)]) {
			t.Fatal("range proof", off, e)
		}
		sizes = append(sizes, int64(q.bytes))
		calls = append(calls, int64(q.reads))
		frs = append(frs, int64(q.frames))
	}
	largest := int64(0)
	for _, f := range a.h.frames {
		largest = max(largest, f.span)
	}
	return len(a.h.frames), int(largest), int(lr64P95(sizes)), int(lr64P95(calls)), lr64P95(frs), lr64P95(times)
}

type lr64Basis struct {
	*bytes.Reader
	reads, n int
}

func (r *lr64Basis) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.Reader.ReadAt(p, off)
	r.reads++
	r.n += n
	return n, e
}

func lr64Warm(t *testing.T, blob, b, x []byte) (int64, int64, int64, int64) {
	a := lr64ReadArchive(t, blob, b)
	var cache []*xdProg
	var resident int64
	for i, f := range a.h.frames {
		ops, e := xdDecodeFrame(&a.h, i, a.blob[f.poff:f.poff+f.plen])
		if e != nil {
			t.Fatal(e)
		}
		p := xdCompile(f, ops)
		if p == nil {
			t.Fatal("DF42 compile")
		}
		resident += p.size()
		cache = append(cache, p)
	}
	r := rand.New(rand.NewSource(6404))
	basis := &lr64Basis{Reader: bytes.NewReader(b)}
	var scratch [4096]byte
	var charged, calls, times []int64
	var state authExecState
	for k := range 257 {
		off := r.Intn(len(x) - len(scratch) + 1)
		if k%11 == 0 {
			off = min(max(0, (k%9)*16384-1800), len(x)-len(scratch))
		}
		end := int64(off + len(scratch))
		basis.reads, basis.n = 0, 0
		start := time.Now()
		for i := sort.Search(len(cache), func(i int) bool { return cache[i].tpos+cache[i].span > int64(off) }); i < len(cache); i++ {
			pr := cache[i]
			if pr.tpos >= end {
				break
			}
			lo, hi := max(pr.tpos, int64(off)), min(end, pr.tpos+pr.span)
			n, e := xdExecShared(&state, pr, []authBody{basis}, scratch[lo-int64(off):hi-int64(off)], lo)
			if e != nil || int64(n) != hi-lo {
				t.Fatal("DF42 warm range", e)
			}
		}
		times = append(times, time.Since(start).Nanoseconds())
		charged = append(charged, int64(basis.n))
		calls = append(calls, int64(basis.reads))
		if !bytes.Equal(scratch[:], x[off:int(end)]) {
			t.Fatal("DF42 warm bytes", off)
		}
	}
	return resident, lr64P95(charged), lr64P95(calls), lr64P95(times)
}

func TestLR64NativeFrames(t *testing.T) {
	root := os.Getenv("LR64_ARTIFACTS")
	if root == "" {
		t.Skip("set LR64_ARTIFACTS")
	}
	cases := [][2]string{
		{"Newtonsoft.Json-13.0.2", "Newtonsoft.Json-13.0.3"}, {"Newtonsoft.Json-13.0.3", "Newtonsoft.Json-13.0.4"},
		{"System.Collections.Immutable-9.0.3", "System.Collections.Immutable-9.0.4"}, {"System.Collections.Immutable-10.0.3", "System.Collections.Immutable-10.0.4"},
		{"System.Collections.Immutable-9.0.4", "System.Collections.Immutable-10.0.4"},
	}
	for _, p := range cases {
		load := func(name, kind string) []byte {
			b, e := os.ReadFile(filepath.Join(root, name+".dll", kind))
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
		b, x := load(p[0], "raw"), load(p[1], "raw")
		mb, mx := load(p[0], "mask"), load(p[1], "mask")
		if len(mb) != len(b) || len(mx) != len(x) {
			t.Fatal("coordinate drift")
		}
		ts := time.Now()
		raw := lr64Index(t, b)
		rindex := time.Since(ts)
		ts = time.Now()
		norm := lr64Index(t, mb)
		nindex := time.Since(ts)
		for _, span := range []int{16 << 10, 64 << 10, 256 << 10} {
			var rf, nf, hf, lf []lr64Frame
			var rtime, ntime, literalTime int64
			win, rs := 0, int64(0)
			for off := 0; off < len(x); off += span {
				end := min(off+span, len(x))
				ts = time.Now()
				f := lr64FrameOf(lr64Ops(t, raw, x, x, b, off, end, false), b, x[off:end], int64(off))
				rtime += time.Since(ts).Microseconds()
				ts = time.Now()
				n := lr64FrameOf(lr64Ops(t, norm, mx, x, b, off, end, true), b, x[off:end], int64(off))
				ntime += time.Since(ts).Microseconds()
				ts = time.Now()
				l := lr64FrameOf([]xdOp{{tpos: int64(off), n: int64(end - off), base: -1, lit: x[off:end]}}, b, x[off:end], int64(off))
				literalTime += time.Since(ts).Microseconds()
				rf, nf, lf = append(rf, f), append(nf, n), append(lf, l)
				rs += n.residual
				if len(n.program) < len(f.program) {
					f = n
					win++
				}
				hf = append(hf, f)
			}
			t.Logf("shape64\t%s\t%s\t%d\t%d\t%d\t%d\t%d", p[0], p[1], span, win, rs, rindex.Microseconds(), nindex.Microseconds())
			for _, v := range []struct {
				name string
				v    []lr64Frame
				enc  int64
			}{{"literal", lf, literalTime}, {"raw", rf, rtime}, {"mask", nf, ntime}, {"hybrid", hf, rtime + ntime}} {
				blob := lr64Assemble(v.v, b, x)
				n, m, s, c, f, d := lr64Sample(t, blob, b, x)
				t.Logf("prices64\t%s\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", p[0], p[1], span, v.name, len(blob), n, m, s, c, f, v.enc, d)
				cost, br, bc, ns := lr64Warm(t, blob, b, x)
				t.Logf("warm64\t%s\t%s\t%d\t%s\t%d\t%d\t%d\t%d", p[0], p[1], span, v.name, cost, br, bc, ns)
				path := filepath.Join(root, fmt.Sprintf("%s-%s-%d-%s.lr64", p[0], p[1], span, v.name))
				if e := os.WriteFile(path, blob, 0644); e != nil {
					t.Fatal(e)
				}
			}
			start := time.Now()
			stock, _, e := xdEncodeOpsPol([]xdSrc{{sha: sha256.Sum256(b), data: b}}, xdFromDw(raw.Match(x)), x, sha256.Sum256(x), xdEncOpts{span: int64(span), coding: true, resid: true, demote: true})
			if e != nil {
				t.Fatal(e)
			}
			senc := time.Since(start).Microseconds()
			n, m, s, c, f, ns := lr64Sample(t, stock, b, x)
			t.Logf("prices64\t%s\t%s\t%d\tstock\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", p[0], p[1], span, len(stock), n, m, s, c, f, senc, ns)
			cost, br, bc, warm := lr64Warm(t, stock, b, x)
			t.Logf("warm64\t%s\t%s\t%d\tstock\t%d\t%d\t%d\t%d", p[0], p[1], span, cost, br, bc, warm)
		}
	}
}
