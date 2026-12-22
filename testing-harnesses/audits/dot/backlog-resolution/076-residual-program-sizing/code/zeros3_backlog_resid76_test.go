package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func resid76Original(fops []xdOp, at xdBaseAt, size func(b int) int64) ([]byte, []xdOp) {
	ops := make([]xdOp, 0, len(fops)+8)
	any := false
	for i, op := range fops {
		if op.base >= 0 {
			ops = append(ops, op)
			continue
		}
		lit, lf, lb := op.lit, 0, 0
		var p, nx xdOp
		var fwd, back []byte // base bytes after the previous copy and before the next one
		if i > 0 && fops[i-1].base >= 0 {
			p = fops[i-1]
			if e := p.off + p.n; e < size(p.base) {
				fwd = at(p.base, e, int64(len(lit)))
				lf = xdResidReach(lit, fwd, false)
			}
		}
		if i+1 < len(fops) && fops[i+1].base >= 0 {
			nx = fops[i+1]
			s := max(0, nx.off-int64(len(lit)-lf))
			back = at(nx.base, s, nx.off-s)
			lb = xdResidReach(lit[lf:], back, true)
		}
		if lf > 0 {
			ops = append(ops, xdOp{tpos: op.tpos, n: int64(lf), base: p.base, off: p.off + p.n, res: xdResidual(lit[:lf], fwd)})
		}
		if mid := len(lit) - lf - lb; mid > 0 {
			ops = append(ops, xdOp{tpos: op.tpos + int64(lf), n: int64(mid), base: -1, lit: lit[lf : lf+mid]})
		}
		if lb > 0 {
			ops = append(ops, xdOp{tpos: op.tpos + int64(len(lit)-lb), n: int64(lb), base: nx.base, off: nx.off - int64(lb), res: xdResidual(lit[len(lit)-lb:], back[len(back)-lb:])})
		}
		any = any || lf+lb > 0
	}
	if !any {
		return nil, nil
	}
	var shift [xdMaxBases]int64
	var head, lits, res []byte
	for _, op := range ops {
		if op.base < 0 {
			head = binary.AppendUvarint(append(head, 0), uint64(op.n))
			lits = append(lits, op.lit...)
			continue
		}
		d := op.off - (op.tpos + shift[op.base])
		switch {
		case op.res != nil:
			head = binary.AppendUvarint(append(head, 3), uint64(op.base))
			head = binary.AppendUvarint(head, uint64(d<<1)^uint64(d>>63))
			res = append(res, op.res...)
		case d < -xdShiftNear || d > xdShiftNear:
			head = binary.AppendUvarint(append(head, 1), uint64(op.base))
			head = binary.AppendUvarint(head, uint64(op.off))
		default:
			head = binary.AppendUvarint(append(head, 2), uint64(op.base))
			head = binary.AppendUvarint(head, uint64(d<<1)^uint64(d>>63))
		}
		head = binary.AppendUvarint(head, uint64(op.n))
		shift[op.base] = op.off - op.tpos
	}
	p := binary.AppendUvarint(nil, uint64(len(res)))
	p = append(p, res...)
	p = binary.AppendUvarint(p, uint64(len(lits)))
	return append(append(p, lits...), head...), ops
}

func TestBacklogResid76(t *testing.T) {
	root := os.Getenv("ZEROS3_RESID76_ROOT")
	if root == "" {
		t.Fatal("supply corpus")
	}
	type panel struct {
		name         string
		base, target []byte
		ops          []xdOp
	}
	var all []panel
	r := rand.New(rand.NewPCG(76, 1))
	b := make([]byte, 256<<10)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	target := bytes.Clone(b)
	var ops []xdOp
	for off := 0; off < len(b); {
		n := min(64, len(b)-off)
		ops = append(ops, xdOp{tpos: int64(off), n: int64(n), base: 0, off: int64(off)})
		off += n
		n = min(512, len(b)-off)
		if n == 0 {
			break
		}
		for j := 0; j < n; j += 17 {
			target[off+j]++
		}
		ops = append(ops, xdOp{tpos: int64(off), n: int64(n), base: -1, lit: target[off : off+n]})
		off += n
	}
	all = append(all, panel{"residual-rich-control", b, target, ops})
	sources := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for i := 1; i < len(sources); i++ {
		a, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", sources[i-1]+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", sources[i]+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, panel{"source-" + sources[i][:8], a, b, nil})
	}
	getType := func(sha string) []byte {
		f, e := elf.Open(filepath.Join(root, "exe71", sha, "zeros3"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		b, e := f.Section(".go.type").Data()
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	all = append(all, panel{"authentic-Go-type", getType(sources[0]), getType(sources[2]), nil})
	for _, x := range all {
		t.Run(x.name, func(t *testing.T) {
			if x.ops == nil {
				idx, e := dwDcoreBuildIndex([][]byte{x.base}, dwDcoreDefaultParams())
				if e != nil {
					t.Fatal(e)
				}
				x.ops = xdFromDw(idx.Match(x.target))
			}
			at := xdSrcsAt([][]byte{x.base})
			size := func(int) int64 { return int64(len(x.base)) }
			var frames [][]xdOp
			for lo := 0; lo < len(x.ops); {
				hi := lo
				var n int64
				for hi < len(x.ops) && n < 64<<10 {
					n += x.ops[hi].n
					hi++
				}
				frames = append(frames, x.ops[lo:hi])
				lo = hi
			}
			equal := func(a, b xdOp) bool {
				return a.tpos == b.tpos && a.n == b.n && a.base == b.base && a.off == b.off && bytes.Equal(a.lit, b.lit) && bytes.Equal(a.res, b.res)
			}
			succ := 0
			var expect [][32]byte
			for _, f := range frames {
				a, ao := resid76Original(f, at, size)
				v, vo := xdResidProgram(f, at, size)
				if !bytes.Equal(a, v) || !slices.EqualFunc(ao, vo, equal) {
					t.Fatal("native residual program differs")
				}
				if len(a) > 0 {
					succ++
				}
				expect = append(expect, sha256.Sum256(a))
			}
			for trial := 0; trial < 4; trial++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				for repeat := 0; repeat < 4; repeat++ {
					for i, f := range frames {
						v, _ := xdResidProgram(f, at, size)
						if sha256.Sum256(v) != expect[i] {
							t.Fatal("replay differs")
						}
					}
				}
				elapsed := time.Since(now)
				runtime.ReadMemStats(&b)
				t.Logf("trial=%d bytes=%d ops=%d frames=%d residual_frames=%d alloc=%d elapsed=%s", trial, len(x.target), len(x.ops), len(frames), succ, b.TotalAlloc-a.TotalAlloc, elapsed)
			}
			o := (AuthPolicy{}).norm()
			o.noLZRCFrames = true
			blob, refs, e := xdEncodeOpsPol([]xdSrc{{sha256.Sum256(x.base), x.base}}, x.ops, x.target, sha256.Sum256(x.target), o.xdOpts())
			if e != nil {
				t.Fatal(e)
			}
			h, more, e := xdParseHeader(blob)
			if e != nil || more {
				t.Fatal("native header")
			}
			dict := func(segs []xdDictSeg) ([]byte, error) {
				var d []byte
				for _, s := range segs {
					d = append(d, x.base[s.off:s.off+s.n]...)
				}
				return d, nil
			}
			out := make([]byte, h.size)
			for i, f := range h.frames {
				ops, e := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], dict)
				if e != nil {
					t.Fatal(e)
				}
				for _, o := range ops {
					if o.base < 0 {
						copy(out[o.tpos:], o.lit)
					} else {
						copy(out[o.tpos:o.tpos+o.n], x.base[o.off:o.off+o.n])
						for k, v := range o.res {
							out[o.tpos+int64(k)] += v
						}
					}
				}
			}
			if !bytes.Equal(out, x.target) {
				t.Fatal("native envelope decode differs")
			}
			t.Logf("native_envelope=%d refs=%d sha=%x", len(blob), len(refs), sha256.Sum256(blob))
		})
	}
}
