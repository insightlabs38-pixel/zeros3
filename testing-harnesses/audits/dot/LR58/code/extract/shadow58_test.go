package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

var lr58Bad = errors.New("LR58 metadata projection mismatch")

const lr58Root = 112
const lr58Ref = 64

type lr58Fr struct {
	first, n, at, length int
	lo, rank             int64
	sha                  [32]byte
}
type lr58Seal struct {
	head, source [32]byte
	rootN, fileN int
}
type lr58Read struct {
	r        io.ReaderAt
	calls, n int
}

func (r *lr58Read) get(off, n int) ([]byte, error) {
	if off < 0 || n < 0 || n > 16<<20 {
		return nil, lr58Bad
	}
	b := make([]byte, n)
	k, e := r.r.ReadAt(b, int64(off))
	r.calls++
	r.n += k
	if k != n || (e != nil && e != io.EOF) {
		return nil, lr58Bad
	}
	return b, nil
}
func lr58Var(b []byte, v uint64) []byte { return binary.AppendUvarint(b, v) }
func lr58Blob(b, p []byte) []byte       { return append(lr58Var(b, uint64(len(p))), p...) }

type lr58R struct {
	p   []byte
	bad bool
}

func (r *lr58R) u() uint64 {
	x, n := binary.Uvarint(r.p)
	if n <= 0 || n != repSSuvLen(x) {
		r.bad = true
		return 0
	}
	r.p = r.p[n:]
	return x
}
func (r *lr58R) take(n uint64) []byte {
	if n > uint64(len(r.p)) {
		r.bad = true
		return nil
	}
	x := r.p[:n]
	r.p = r.p[n:]
	return x
}
func lr58EncBlock(dst []byte, v repSSBlockRec) []byte {
	dst = lr58Var(dst, v.CSize)
	dst = append(dst, v.Trailer[:]...)
	dst = lr58Var(dst, uint64(v.Entries))
	dst = lr58Var(dst, v.Decoded)
	dst = append(dst, v.Pred)
	dst = lr58Blob(dst, v.Cmds)
	dst = lr58Blob(dst, v.Zstd)
	dst = lr58Blob(dst, v.LZ4)
	if v.Explicit == nil {
		return append(dst, 0)
	}
	dst = append(dst, 1)
	dst = lr58Var(dst, uint64(len(v.Explicit.Restarts)))
	for _, x := range v.Explicit.Restarts {
		dst = lr58Var(dst, uint64(x))
	}
	dst = lr58Var(dst, uint64(len(v.Explicit.Shared)))
	for _, x := range v.Explicit.Shared {
		dst = lr58Var(dst, uint64(x))
	}
	return dst
}
func (r *lr58R) block(l repSSLimits) (repSSBlockRec, error) {
	var x repSSBlockRec
	x.CSize = r.u()
	copy(x.Trailer[:], r.take(repSStrailerLen))
	ent := r.u()
	x.Decoded = r.u()
	p := r.take(1)
	if len(p) != 1 || x.CSize > uint64(l.MaxBlockBytes) || ent > uint64(l.MaxEntries) || x.Decoded > uint64(l.MaxDecoded) {
		return x, lr58Bad
	}
	x.Entries = uint32(ent)
	x.Pred = p[0]
	x.Cmds = r.take(r.u())
	x.Zstd = r.take(r.u())
	x.LZ4 = r.take(r.u())
	p = r.take(1)
	if len(p) != 1 || p[0] > 1 {
		return x, lr58Bad
	}
	if p[0] == 1 {
		x.Explicit = &repSSExplicit{}
		for i := 0; i < 2; i++ {
			n := r.u()
			if r.bad || n > uint64(len(r.p)) || n > uint64(l.MaxEntries)+1 {
				return x, lr58Bad
			}
			z := make([]uint32, n)
			for j := range z {
				v := r.u()
				if v > 1<<32-1 {
					return x, lr58Bad
				}
				z[j] = uint32(v)
			}
			if i == 0 {
				x.Explicit.Restarts = z
			} else {
				x.Explicit.Shared = z
			}
		}
	}
	if r.bad {
		return x, lr58Bad
	}
	return x, nil
}
func lr58WriteRef(b []byte, v lr58Fr) {
	for i, x := range []int{v.first, v.n, v.at, v.length} {
		binary.LittleEndian.PutUint32(b[i*4:], uint32(x))
	}
	binary.LittleEndian.PutUint64(b[16:], uint64(v.lo))
	binary.LittleEndian.PutUint64(b[24:], uint64(v.rank))
	copy(b[32:], v.sha[:])
}
func lr58ReadRef(b []byte) lr58Fr {
	v := lr58Fr{first: int(binary.LittleEndian.Uint32(b)), n: int(binary.LittleEndian.Uint32(b[4:])), at: int(binary.LittleEndian.Uint32(b[8:])), length: int(binary.LittleEndian.Uint32(b[12:])), lo: int64(binary.LittleEndian.Uint64(b[16:])), rank: int64(binary.LittleEndian.Uint64(b[24:]))}
	copy(v.sha[:], b[32:64])
	return v
}

var lr58Policy = sha256.Sum256([]byte("df41:7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187:structured-SST-limits:projection-1"))

func lr58ShadowBuild(x ma99SSTCase, stride int, local, compact, packed bool) ([]byte, lr58Seal) {
	r := x.pr
	if r.Form != repSSFormUKV && r.Form != repSSFormBlocks {
		panic("form")
	}
	var meta []byte
	for _, v := range []uint64{uint64(r.Form), uint64(r.Size), uint64(r.TailLen), uint64(r.RestartInterval), uint64(len(r.Blocks)), uint64(len(r.Groups)), uint64(len(x.obj.Members))} {
		meta = lr58Var(meta, v)
	}
	for _, g := range r.Groups {
		meta = lr58Var(meta, uint64(g))
	}
	if r.Form.trailersInRecipe() && !local {
		meta = lr58Blob(meta, repSSappendTrailers(nil, r.Trailers))
	}
	for _, m := range x.obj.Members {
		if m.Role != repStored {
			panic("role")
		}
		meta = append(meta, m.SHA[:]...)
		meta = lr58Var(meta, uint64(m.Size))
	}
	n := (len(r.Blocks) + stride - 1) / stride
	out := make([]byte, lr58Root+n*lr58Ref)
	copy(out, "LR58SST1")
	copy(out[8:], lr58Policy[:])
	src := sha256.Sum256(x.recipe)
	copy(out[40:], src[:])
	if local {
		out[96] = 1
	}
	if compact {
		out[97] = 1
	}
	if packed {
		out[98] = 1
	}
	binary.LittleEndian.PutUint32(out[72:], uint32(n))
	binary.LittleEndian.PutUint32(out[76:], uint32(len(meta)))
	out = append(out, meta...)
	head := len(out)
	var pos, rank int64
	var compressor *packCompressor
	if packed {
		compressor = newPackCompressor()
	}
	for j := 0; j < n; j++ {
		i := j * stride
		c := min(stride, len(r.Blocks)-i)
		block := r.Blocks[i : i+c]
		v := lr58Fr{first: i, n: c, at: len(out), lo: pos, rank: rank}
		for _, b := range block {
			if compact {
				out = lr58CompactEncode(out, b, r.Form)
			} else {
				out = lr58EncBlock(out, b)
			}
			pos += int64(b.CSize) + repSStrailerLen
			rank += int64(b.Entries)
		}
		if r.Form.trailersInRecipe() && local {
			out = lr58Blob(out, repSSappendTrailers(nil, r.Trailers[v.rank:rank]))
		}
		if compressor != nil {
			src := out[v.at:]
			compressed, codec := compressor.encode(src)
			// Stored codec/length are included in the frame's expected digest.
			envelope := lr58Var([]byte{codec}, uint64(len(src)))
			envelope = append(envelope, compressed...)
			out = append(out[:v.at], envelope...)
		}
		v.length = len(out) - v.at
		v.sha = sha256.Sum256(out[v.at:])
		lr58WriteRef(out[lr58Root+j*lr58Ref:], v)
	}
	if pos+r.TailLen != r.Size {
		panic("data end")
	}
	binary.LittleEndian.PutUint64(out[80:], uint64(head))
	binary.LittleEndian.PutUint64(out[88:], uint64(len(out)))
	return out, lr58Seal{sha256.Sum256(out[:head]), src, head, len(out)}
}

type lr58Shadow struct {
	r                    *lr58Read
	meta                 repSSRecipe
	declared             map[[32]byte]int64
	refs                 []lr58Fr
	blocks, totalRecords int
	loaded               int
	lane                 []repSSBlockRec
	lim                  repSSLimits
	local                bool
	trail                []uint64
	compact              bool
	packed               bool
}

func lr58ShadowOpen(r *lr58Read, a lr58Seal) (*lr58Shadow, error) {
	h, e := r.get(0, lr58Root)
	if e != nil || !bytes.Equal(h[:8], []byte("LR58SST1")) || !bytes.Equal(h[8:40], lr58Policy[:]) || !bytes.Equal(h[40:72], a.source[:]) {
		return nil, lr58Bad
	}
	n, t := int(binary.LittleEndian.Uint32(h[72:])), int(binary.LittleEndian.Uint32(h[76:]))
	l := repStructuredSSTLimits().norm()
	if n < 0 || n > l.MaxBlocks || t < 0 || t > 16<<20 || lr58Root+n*lr58Ref+t != a.rootN || uint64(a.rootN) != binary.LittleEndian.Uint64(h[80:]) || uint64(a.fileN) != binary.LittleEndian.Uint64(h[88:]) || a.rootN > a.fileN {
		return nil, lr58Bad
	}
	rest, e := r.get(lr58Root, a.rootN-lr58Root)
	if e != nil || sha256.Sum256(append(h, rest...)) != a.head {
		return nil, lr58Bad
	}
	if h[96] > 1 || h[97] > 1 || h[98] > 1 {
		return nil, lr58Bad
	}
	x := &lr58Shadow{r: r, lim: l, loaded: -1, local: h[96] == 1, compact: h[97] == 1, packed: h[98] == 1}
	m := lr58R{p: rest[n*lr58Ref:]}
	fsz, sz, tail, restart, num, ng, ni := m.u(), m.u(), m.u(), m.u(), m.u(), m.u(), m.u()
	if (fsz != uint64(repSSFormBlocks) && fsz != uint64(repSSFormUKV)) || sz > uint64(repMaxInspect) || tail > uint64(l.MaxTail) || tail > sz || restart > 1<<20 || num > uint64(l.MaxBlocks) || ng > 2<<20 || ng > uint64(len(m.p)) || ni > 1<<18 || ni > uint64(len(m.p))/33 {
		return nil, lr58Bad
	}
	x.blocks = int(num)
	x.meta = repSSRecipe{Form: repSSForm(fsz), Size: int64(sz), TailLen: int64(tail), RestartInterval: uint32(restart), Groups: make([]uint32, ng), Digests: make([]repSSID, ni)}
	if x.meta.Form == repSSFormBlocks {
		if ng != 0 || ni != num+1 {
			return nil, lr58Bad
		}
	} else if ni != ng*uint64(x.meta.Form.streams())+1 {
		return nil, lr58Bad
	}
	for i := range x.meta.Groups {
		v := m.u()
		if v == 0 || v > 2<<20 || x.totalRecords+int(v) > 2<<20 {
			return nil, lr58Bad
		}
		x.meta.Groups[i] = uint32(v)
		x.totalRecords += int(v)
	}
	if x.meta.Form.trailersInRecipe() && !x.local {
		var e error
		x.meta.Trailers, e = lr58Trailers(&m, x.totalRecords)
		if e != nil {
			return nil, e
		}
	}
	x.declared = make(map[[32]byte]int64, ni)
	for i := range x.meta.Digests {
		copy(x.meta.Digests[i][:], m.take(32))
		n := m.u()
		if n > 32<<20 {
			return nil, lr58Bad
		}
		x.declared[x.meta.Digests[i]] = int64(n)
	}
	if m.bad || len(m.p) != 0 {
		return nil, lr58Bad
	}
	x.refs = make([]lr58Fr, n)
	k, at := 0, a.rootN
	for i := range x.refs {
		v := lr58ReadRef(rest[i*lr58Ref:])
		if v.first != k || v.n < 1 || v.n > x.blocks-k || v.at != at || v.length <= 0 || v.length > a.fileN-v.at || v.lo < 0 || v.lo >= int64(sz-tail) || v.rank < 0 || v.rank > int64(x.totalRecords) {
			return nil, lr58Bad
		}
		if i == 0 && (v.lo != 0 || v.rank != 0) {
			return nil, lr58Bad
		}
		if i > 0 && (v.lo <= x.refs[i-1].lo || v.rank < x.refs[i-1].rank) {
			return nil, lr58Bad
		}
		x.refs[i] = v
		k += v.n
		at += v.length
	}
	if k != x.blocks || at != a.fileN {
		return nil, lr58Bad
	}
	return x, nil
}
func (x *lr58Shadow) load(i int) error {
	if i == x.loaded {
		return nil
	}
	if i < 0 || i >= len(x.refs) {
		return lr58Bad
	}
	v := x.refs[i]
	p, e := x.r.get(v.at, v.length)
	if e != nil || sha256.Sum256(p) != v.sha {
		return lr58Bad
	}
	if x.packed {
		m := lr58R{p: p}
		code := m.take(1)
		n := m.u()
		if m.bad || len(code) != 1 || n > uint64(x.lim.MaxRecipe) {
			return lr58Bad
		}
		switch code[0] {
		case packCodecRaw:
			p = m.p
		case packCodecDeflate:
			r := flate.NewReader(bytes.NewReader(m.p))
			p, e = io.ReadAll(io.LimitReader(r, int64(n)+1))
			r.Close()
			if e != nil {
				return lr58Bad
			}
		default:
			return lr58Bad
		}
		if uint64(len(p)) != n {
			return lr58Bad
		}
	}
	m := lr58R{p: p}
	a := make([]repSSBlockRec, v.n)
	hi, r1 := x.meta.Size-x.meta.TailLen, int64(x.totalRecords)
	if i+1 < len(x.refs) {
		hi, r1 = x.refs[i+1].lo, x.refs[i+1].rank
	}
	lo, r0 := v.lo, v.rank
	for k := range a {
		var b repSSBlockRec
		var e error
		if x.compact {
			b, e = m.compact(x.lim, x.meta.Form)
		} else {
			b, e = m.block(x.lim)
		}
		if e != nil {
			return e
		}
		a[k] = b
		lo += int64(b.CSize) + repSStrailerLen
		r0 += int64(b.Entries)
	}
	var trail []uint64
	if x.meta.Form.trailersInRecipe() && x.local {
		var e error
		trail, e = lr58Trailers(&m, int(r1-v.rank))
		if e != nil {
			return e
		}
	}
	if len(m.p) != 0 || lo != hi || r0 != r1 {
		return lr58Bad
	}
	x.loaded, x.lane, x.trail = i, a, trail
	return nil
}
func (x *lr58Shadow) find(off int64) (int, int64, int64, error) {
	end := x.meta.Size - x.meta.TailLen
	if off >= end {
		return x.blocks, end, int64(x.totalRecords), nil
	}
	i := sort.Search(len(x.refs), func(i int) bool { return x.refs[i].lo > off }) - 1
	if e := x.load(i); e != nil {
		return 0, 0, 0, e
	}
	v := x.refs[i]
	lo, r0 := v.lo, v.rank
	for k, b := range x.lane {
		n := int64(b.CSize) + repSStrailerLen
		if n > off-lo {
			return v.first + k, lo, r0, nil
		}
		lo += n
		r0 += int64(b.Entries)
	}
	return 0, 0, 0, lr58Bad
}
func (x *lr58Shadow) block(i int) (*repSSBlockRec, error) {
	k := sort.Search(len(x.refs), func(k int) bool { return x.refs[k].first+x.refs[k].n > i })
	if e := x.load(k); e != nil {
		return nil, e
	}
	j := i - x.refs[k].first
	if j < 0 || j >= len(x.lane) {
		return nil, lr58Bad
	}
	return &x.lane[j], nil
}
func lr58Trailers(m *lr58R, n int) ([]uint64, error) {
	b := m.take(m.u())
	if m.bad || n < 0 || n > len(b) {
		return nil, lr58Bad
	}
	r := repSSrd{b: b}
	v := repSSreadTrailers(&r, n)
	if r.err != nil || r.pos != len(b) || len(v) != n {
		return nil, lr58Bad
	}
	return v, nil
}
func (x *lr58Shadow) trailer(i int64) (uint64, error) {
	k := sort.Search(len(x.refs), func(j int) bool { return x.refs[j].rank > i }) - 1
	if e := x.load(k); e != nil {
		return 0, e
	}
	off := i - x.refs[k].rank
	if off < 0 || off >= int64(len(x.trail)) {
		return 0, lr58Bad
	}
	return x.trail[off], nil
}
func (x *lr58Shadow) read(w io.Writer, c *repCall, start, n int64) (repSSRangeStats, error) {
	c.declared = x.declared
	a := &lr58Access{count: x.blocks, find: x.find, block: x.block}
	if x.local {
		a.trailer = x.trailer
	}
	return lr58SSTSparseRange(w, &x.meta, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, start, n, x.lim, nil, a)
}
func TestLR58ShadowNative(t *testing.T) {
	temp := t.TempDir()
	for _, p := range ma99Paths(t) {
		if strings.Contains(p, "sqlite-zstd") {
			continue
		}
		d := ma99GoRead(t, p)
		for _, f := range []repSSForm{repSSFormBlocks, repSSFormUKV} {
			x := ma99SS(t, d, f)
			for _, stride := range []int{16, 64, 256, 1024} {
				for _, local := range []bool{false, true} {
					if local && !x.pr.Form.trailersInRecipe() {
						continue
					}
					for _, compact := range []bool{false, true} {
						for _, packed := range []bool{false, true} {
							if packed && !compact {
								continue
							}
							blob, seal := lr58ShadowBuild(x, stride, local, compact, packed)
							fn := filepath.Join(temp, "side.bin")
							lr58Put(t, fn, blob)
							file, e := os.Open(fn)
							if e != nil {
								t.Fatal(e)
							}
							x.src.track = true
							var read, calls int
							var elapsed int64
							nq := 0
							h := sha256.New()
							for _, at := range []int{0, 1, 4095, len(d) / 3, len(d) / 2, len(d) - 4192, len(d) - 31, len(d)} {
								n := min(4096, len(d)-at)
								x.src.stat, x.src.read = nil, nil
								orig, s0, e := repSCReadSSTRange(x.c(nil), int64(at), int64(n))
								if e != nil || !bytes.Equal(orig, d[at:at+n]) {
									t.Fatal(e)
								}
								trace := fmt.Sprint(x.src.stat, x.src.read)
								x.src.stat, x.src.read = nil, nil
								r := &lr58Read{r: file}
								t0 := time.Now()
								a, e := lr58ShadowOpen(r, seal)
								if e != nil {
									t.Fatal(p, f, stride, e)
								}
								var b bytes.Buffer
								s1, e := a.read(&b, x.c(nil), int64(at), int64(n))
								elapsed += time.Since(t0).Nanoseconds()
								if e != nil || s0 != s1 || trace != fmt.Sprint(x.src.stat, x.src.read) || !bytes.Equal(b.Bytes(), orig) {
									t.Fatal(p, f, stride, at, s0, s1, e)
								}
								_, _ = h.Write(orig)
								read += r.n
								calls += r.calls
								nq++
							}
							if e = file.Close(); e != nil {
								t.Fatal(e)
							}
							// Scope and first touched metadata record remain authenticated on reopen.
							bad := bytes.Clone(blob)
							bad[seal.rootN] ^= 1
							a, e := lr58ShadowOpen(&lr58Read{r: bytes.NewReader(bad)}, seal)
							if e != nil {
								t.Fatal(e)
							}
							x.src.stat, x.src.read = nil, nil
							if _, e = a.read(io.Discard, x.c(nil), 0, 4096); !errors.Is(e, lr58Bad) || len(x.src.read) != 0 {
								t.Fatal("corrupt side data", e)
							}
							t.Logf("shadow\t%s\t%d\t%d\t%t\t%t\t%t\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x", filepath.Base(p), f, stride, local, compact, packed, len(x.recipe), len(blob), seal.rootN, nq, read, calls, elapsed, h.Sum(nil))
						}
					}
				}
			}
		}
	}
}
