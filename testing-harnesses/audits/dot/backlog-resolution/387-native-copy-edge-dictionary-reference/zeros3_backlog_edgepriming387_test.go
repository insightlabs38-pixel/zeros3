package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ed387Block struct {
	base           int
	off, n, weight int64
}

func edge387Segments(f *xdEncFrame, srcs [][]byte, width int64) []xdDictSeg {
	weights := map[[2]int64]int64{}
	add := func(base int, lo, hi, weight int64) {
		if base < 0 || base >= len(srcs) {
			return
		}
		size := int64(len(srcs[base]))
		lo = max(int64(0), lo)
		hi = min(size, hi)
		if lo >= hi {
			return
		}
		for at := lo / width * width; at < hi; at += width {
			weights[[2]int64{int64(base), at}] += weight
		}
	}
	for i, o := range f.ops {
		if o.base >= 0 || o.n == 0 {
			continue
		}
		w := min(o.n, int64(4096))
		if i > 0 {
			p := f.ops[i-1]
			if p.base >= 0 {
				at := p.off + p.n
				add(p.base, at-2048, at+2048, w)
			}
		}
		if i+1 < len(f.ops) {
			q := f.ops[i+1]
			if q.base >= 0 {
				add(q.base, q.off-2048, q.off+2048, w)
			}
		}
		if i > 0 && i+1 < len(f.ops) {
			p, q := f.ops[i-1], f.ops[i+1]
			if p.base >= 0 && p.base == q.base && q.off >= p.off+p.n && q.off-(p.off+p.n) <= 8192 {
				add(p.base, p.off+p.n-1024, q.off+1024, w)
			}
		}
	}
	blocks := make([]ed387Block, 0, len(weights))
	for k, w := range weights {
		n := min(width, int64(len(srcs[k[0]]))-k[1])
		blocks = append(blocks, ed387Block{int(k[0]), k[1], n, w})
	}
	slices.SortFunc(blocks, func(a, b ed387Block) int {
		if c := cmp.Compare(b.weight, a.weight); c != 0 {
			return c
		}
		if c := cmp.Compare(a.base, b.base); c != 0 {
			return c
		}
		return cmp.Compare(a.off, b.off)
	})
	var chosen []ed387Block
	var n int64
	for _, b := range blocks {
		if n+b.n > xdDictMax {
			continue
		}
		chosen = append(chosen, b)
		n += b.n
	}
	for len(chosen) > 0 {
		ordered := slices.Clone(chosen)
		slices.SortFunc(ordered, func(a, b ed387Block) int {
			if c := cmp.Compare(a.base, b.base); c != 0 {
				return c
			}
			return cmp.Compare(a.off, b.off)
		})
		var out []xdDictSeg
		for _, b := range ordered {
			if i := len(out) - 1; i >= 0 && out[i].base == b.base && out[i].off+out[i].n == b.off {
				out[i].n += b.n
			} else {
				out = append(out, xdDictSeg{b.base, b.off, b.n})
			}
		}
		if len(out) <= xdDictMaxSegs {
			return out
		}
		chosen = chosen[:len(chosen)-1]
	}
	return nil
}
func edge387FramePayload(f *xdEncFrame, tgt []byte, srcs [][]byte, at xdBaseAt, size func(int) int64, idx *xdDictIndex, coding, resid, demote, lean bool) (byte, []byte, []xdOp) {
	mode, best, ops := xdFramePayload(f, tgt, srcs, at, size, idx, coding, resid, demote, lean)
	if len(f.lits) == 0 {
		return mode, best, ops
	}
	progs := []struct {
		flag byte
		data []byte
	}{{0, f.prog}}
	if coding {
		progs = append(progs, struct {
			flag byte
			data []byte
		}{xdModeShift, xdRecode(f, false)}, struct {
			flag byte
			data []byte
		}{xdModeShift | xdModeSplit, xdRecode(f, true)})
	}
	var prior []xdDictSeg
	for _, width := range []int64{1024, 4096} {
		segs := edge387Segments(f, srcs, width)
		if len(segs) == 0 || slices.Equal(segs, prior) {
			continue
		}
		prior = segs
		desc := xdDictDesc(segs)
		dict := make([]byte, 0, xdDictMax)
		for _, q := range segs {
			dict = append(dict, srcs[q.base][q.off:q.off+q.n]...)
		}
		for _, p := range progs {
			z := xdDeflateDict(p.data, dict)
			if len(desc)+len(z) < len(best) {
				mode = p.flag | xdModeDeflate | xdModeDict
				best = append(slices.Clone(desc), z...)
				ops = f.ops
			}
		}
	}
	return mode, best, ops
}
func ed387Check(t *testing.T, blob, a, b []byte) (dictBytes, frames, dictFrames int) {
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		t.Fatal("native header", e)
	}
	if h.sha != sha256.Sum256(b) || h.size != int64(len(b)) {
		t.Fatal("native identity")
	}
	for i, f := range h.frames {
		p := blob[f.poff : f.poff+f.plen]
		frames++
		if f.mode&xdModeDict != 0 {
			segs, _, e := xdParseDictDesc(&h, p)
			if e != nil {
				t.Fatal(e)
			}
			dictFrames++
			for _, q := range segs {
				dictBytes += int(q.n)
			}
		}
		dict := func(segs []xdDictSeg) ([]byte, error) {
			var d []byte
			for _, q := range segs {
				if q.base != 0 || q.off < 0 || q.n <= 0 || q.off+q.n > int64(len(a)) {
					return nil, fmt.Errorf("dict geometry")
				}
				d = append(d, a[q.off:q.off+q.n]...)
			}
			return d, nil
		}
		prog, e := xdLowerFrame(&h, i, p, dict)
		if e != nil {
			t.Fatal("native lower", e)
		}
		var out []byte
		for _, o := range prog.ops(nil, prog.tpos, prog.tpos+prog.span, len(prog.rel)) {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(a)) {
				t.Fatal("base geometry")
			}
			q := a[o.off : o.off+o.n]
			if o.res != nil {
				for j, v := range q {
					out = append(out, v+o.res[j])
				}
			} else {
				out = append(out, q...)
			}
		}
		if !bytes.Equal(out, b[f.tpos:f.tpos+f.span]) {
			t.Fatal("exact native frame", i)
		}
	}
	return
}
func ed387Panel(t *testing.T, name string, a, b []byte) {
	t.Helper()
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	bases := []xdSrc{src}
	ops := xdFromDw(x.Match(b))
	for rep := range 2 {
		for j := range 4 {
			mode := (rep + j) % 4
			o := xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true, dict: mode != 0}
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			var blob []byte
			if mode < 2 {
				blob, _, _, e = xdEncodeFramed(bases, ops, b, sha256.Sum256(b), o.span, o.program, o)
			} else {
				blob, _, _, e = edge387EncodeFramed(bases, ops, b, sha256.Sum256(b), o.span, o.program, o, mode == 2)
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&m1)
			alloc := m1.TotalAlloc - m0.TotalAlloc
			if e != nil {
				t.Fatal(e)
			}
			d, f, df := ed387Check(t, blob, a, b)
			pstart := time.Now()
			pub, e := xdRecodeFrames(blob, bases, xdCoders{static: true, lzrc: true}, 0, 0)
			pw := time.Since(pstart)
			if e != nil {
				t.Fatal(e)
			}
			pd, pf, pdf := ed387Check(t, pub, a, b)
			if pf != f {
				t.Fatal("frame count")
			}
			t.Logf("family=%s source=%d target=%d rotation=%d mode=%s initial=%d published=%d dict_logical=%d dict_frames=%d final_dict_logical=%d final_dict_frames=%d frames=%d encode=%s alloc=%d publish=%s", name, len(a), len(b), rep, []string{"none", "native", "copy-edge-only", "native-plus-edge"}[mode], len(blob), len(pub), d, df, pd, pdf, f, wall, alloc, pw)
		}
	}
}
func ed387Read(t *testing.T, p string) []byte {
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ed387Dir(t *testing.T, a, b, ext string) ([]byte, []byte) {
	var paths []string
	e := filepath.WalkDir(a, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ext {
			r, e := filepath.Rel(a, p)
			if e != nil {
				return e
			}
			if _, e = os.Stat(filepath.Join(b, r)); e == nil {
				paths = append(paths, r)
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(paths)
	var l, r []byte
	for _, p := range paths {
		x, y := ed387Read(t, filepath.Join(a, p)), ed387Read(t, filepath.Join(b, p))
		if len(l)+len(x) > 2<<20 || len(r)+len(y) > 2<<20 {
			break
		}
		l = append(l, x...)
		r = append(r, y...)
	}
	if len(l) == 0 || len(r) == 0 {
		t.Fatal("no real pair")
	}
	return l, r
}
func ed387ELF(t *testing.T, p string) []byte {
	f, e := elf.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := f.Section(".go.type")
	if s == nil {
		t.Fatal("missing actual section")
	}
	b, e := s.Data()
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestBacklogCopyEdgePriming387(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	revs := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for i := 1; i < len(revs); i++ {
		a, b := ed387Read(t, filepath.Join(root, "wholetrace47/corpus", revs[i-1]+".go.txt")), ed387Read(t, filepath.Join(root, "wholetrace47/corpus", revs[i]+".go.txt"))
		ed387Panel(t, fmt.Sprintf("Go-%d", i), a[:2<<20], b[:2<<20])
	}
	for _, x := range []struct{ name, a, b, ext string }{{"cldr", "ref64-structured/cldr-dates/01", "ref64-structured/cldr-dates/02", ".json"}, {"gateway", "ref72-structured/gateway-crd/01", "ref72-structured/gateway-crd/05", ".yaml"}} {
		a, b := ed387Dir(t, filepath.Join(root, x.a), filepath.Join(root, x.b), x.ext)
		ed387Panel(t, x.name, a, b)
	}
	ed387Panel(t, "ELF-type", ed387ELF(t, filepath.Join(root, "exe71", revs[0], "zeros3")), ed387ELF(t, filepath.Join(root, "exe71", revs[1], "zeros3")))
}
