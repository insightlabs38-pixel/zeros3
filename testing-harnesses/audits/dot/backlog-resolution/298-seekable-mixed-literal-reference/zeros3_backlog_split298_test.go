package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Experimental split frame. Trusted metadata digest is kept separately,
// not claimed to be a native format; raw slab read verifies 16 KiB blocks.
const split298Block = 16384

type split298 struct {
	meta, coded, raw []byte
	proof            [32]byte
}

func split298U(b []byte, n int64) []byte { return binary.AppendUvarint(b, uint64(n)) }
func split298Encode(ops []xdOp, threshold int) split298 {
	var ins, coded, raw []byte
	for _, o := range ops {
		flag := byte(0)
		switch {
		case o.base >= 0 && o.res != nil:
			flag = 3
		case o.base >= 0:
			flag = 2
		case len(o.lit) >= threshold && len(xdDeflate(o.lit, 1))*100 >= len(o.lit)*97:
			flag = 1
		}
		ins = append(ins, flag)
		ins = split298U(ins, o.n)
		switch flag {
		case 0:
			coded = append(coded, o.lit...)
		case 1:
			raw = append(raw, o.lit...)
		case 2, 3:
			ins = split298U(ins, int64(o.base))
			ins = split298U(ins, o.off)
			if flag == 3 {
				coded = append(coded, o.res...)
			}
		}
	}
	ci := xdDeflate(ins, 6)
	cc := xdDeflate(coded, 6)
	meta := split298U(nil, int64(len(ci)))
	meta = split298U(meta, int64(len(cc)))
	meta = split298U(meta, int64(len(coded)))
	meta = split298U(meta, int64(len(raw)))
	h := sha256.Sum256(cc)
	meta = append(meta, h[:]...)
	for i := 0; i < len(raw); i += split298Block {
		h := sha256.Sum256(raw[i:min(i+split298Block, len(raw))])
		meta = append(meta, h[:]...)
	}
	meta = append(meta, ci...)
	return split298{meta, cc, raw, sha256.Sum256(meta)}
}
func (s split298) size() int { return len(s.meta) + len(s.coded) + len(s.raw) + 32 }
func split298Read(s split298, bases [][]byte, start, span, lo, hi int64) ([]byte, int, error) {
	fail := func() ([]byte, int, error) { return nil, 0, fmt.Errorf("invalid reference frame") }
	if sha256.Sum256(s.meta) != s.proof || lo < start || hi < lo || hi > start+span {
		return fail()
	}
	in := s.meta
	u := func(p *[]byte) (int64, bool) {
		n, k := binary.Uvarint(*p)
		if k <= 0 || n > 1<<32 {
			return 0, false
		}
		*p = (*p)[k:]
		return int64(n), true
	}
	il, a := u(&in)
	cl, b := u(&in)
	plain, c := u(&in)
	rl, d := u(&in)
	if !a || !b || !c || !d || cl != int64(len(s.coded)) || rl != int64(len(s.raw)) {
		return fail()
	}
	blocks := (rl + split298Block - 1) / split298Block
	prefix := 32 + blocks*32
	if prefix+il != int64(len(in)) {
		return fail()
	}
	proof := in[:prefix]
	ins, e := xdInflate(in[prefix:], min(8*span+65536, xdMaxProgram))
	if e != nil {
		return nil, 0, e
	}
	read := len(s.meta) + 32
	var cp []byte
	got := false
	load := func() bool {
		if got {
			return true
		}
		h := sha256.Sum256(s.coded)
		if !bytes.Equal(h[:], proof[:32]) {
			return false
		}
		var err error
		cp, err = xdInflate(s.coded, plain)
		if err != nil || int64(len(cp)) != plain {
			return false
		}
		got = true
		read += len(s.coded)
		return true
	}
	verified := map[int64]bool{}
	var co, ro int64
	pos := start
	out := make([]byte, 0, hi-lo)
	for len(ins) > 0 {
		k := ins[0]
		ins = ins[1:]
		n, ok := u(&ins)
		if !ok || n <= 0 || n > start+span-pos {
			return fail()
		}
		l, r := max(lo, pos)-pos, min(hi, pos+n)-pos
		switch k {
		case 0, 1:
			if k == 0 {
				if co+n > plain {
					return fail()
				}
				if l < r {
					if !load() {
						return fail()
					}
					out = append(out, cp[co+l:co+r]...)
				}
				co += n
			} else {
				if ro+n > rl {
					return fail()
				}
				if l < r {
					for j := (ro + l) / split298Block; j <= (ro+r-1)/split298Block; j++ {
						if !verified[j] {
							a, b := j*split298Block, min((j+1)*split298Block, rl)
							h := sha256.Sum256(s.raw[a:b])
							if !bytes.Equal(h[:], proof[32+j*32:64+j*32]) {
								return fail()
							}
							verified[j] = true
							read += int(b - a)
						}
					}
					out = append(out, s.raw[ro+l:ro+r]...)
				}
				ro += n
			}
		case 2, 3:
			base, ok := u(&ins)
			off, ok2 := u(&ins)
			if !ok || !ok2 || base >= int64(len(bases)) || off+n > int64(len(bases[base])) {
				return fail()
			}
			if k == 3 {
				if co+n > plain {
					return fail()
				}
				if l < r && !load() {
					return fail()
				}
			}
			if l < r {
				for j := l; j < r; j++ {
					x := bases[base][off+j]
					if k == 3 {
						x += cp[co+j]
					}
					out = append(out, x)
				}
			}
			if k == 3 {
				co += n
			}
		default:
			return fail()
		}
		pos += n
	}
	if pos != start+span || co != plain || ro != rl || int64(len(out)) != hi-lo {
		return fail()
	}
	return out, read, nil
}

func split298Panel(t *testing.T, name string, a, b []byte) {
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(x.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: 128 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	published, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	h, more, e := xdParseHeader(published)
	if e != nil || more {
		t.Fatal(e)
	}
	type row struct {
		total, selected, raw, stockRead, splitRead int
		stockSparse, selectedFrames                int
		stockTime, splitTime                       time.Duration
	}
	for _, th := range []int{4096, 16384} {
		var v row
		rd := rand.New(rand.NewSource(298))
		for i, f := range h.frames {
			pay := published[f.poff : f.poff+f.plen]
			v.total += len(pay)
			ops, e := xdDecodeFrame(&h, i, pay)
			if e != nil {
				t.Fatal(e)
			}
			s := split298Encode(ops, th)
			got, _, e := split298Read(s, [][]byte{a}, f.tpos, f.span, f.tpos, f.tpos+f.span)
			if e != nil || !bytes.Equal(got, b[f.tpos:f.tpos+f.span]) {
				t.Fatal("complete split", i, e)
			}
			// Only compare candidates that actually include a raw slab and charge all
			// section metadata + its own proof. Select byte-positive or bounded 5% growth.
			if f.mode == 0 && f.plen >= authRawSparseMin {
				v.stockSparse++
				v.selected += len(pay)
				continue
			}
			if len(s.raw) == 0 || s.size() > len(pay)*105/100 {
				v.selected += len(pay)
				continue
			}
			v.selectedFrames++
			v.selected += s.size()
			v.raw += len(s.raw)
			for j := 0; j < 8; j++ {
				lo := f.tpos + rd.Int63n(f.span)
				hi := min(lo+4096, f.tpos+f.span)
				at := time.Now()
				p, e := xdLowerFrame(&h, i, pay, nil)
				if e != nil {
					t.Fatal(e)
				}
				var orig []byte
				for _, o := range p.ops(nil, lo, hi, len(p.rel)) {
					left, right := max(lo, o.tpos)-o.tpos, min(hi, o.tpos+o.n)-o.tpos
					if o.base < 0 {
						orig = append(orig, o.lit[left:right]...)
					} else {
						for k := left; k < right; k++ {
							c := a[o.off+k]
							if o.res != nil {
								c += o.res[k]
							}
							orig = append(orig, c)
						}
					}
				}
				v.stockTime += time.Since(at)
				v.stockRead += len(pay)
				at = time.Now()
				got, n, e := split298Read(s, [][]byte{a}, f.tpos, f.span, lo, hi)
				v.splitTime += time.Since(at)
				v.splitRead += n
				if e != nil || !bytes.Equal(got, b[lo:hi]) || !bytes.Equal(orig, got) {
					t.Fatal("range", i, j, e, len(orig), len(got))
				}
			}
		}
		t.Logf("family=%s threshold=%d source_sha=%x target_sha=%x frames=%d incumbent_sparse_frames=%d selected_split_frames=%d native_envelope=%d native_payload=%d selected_payload=%d raw_slab=%d stock_selected_frame_read=%d split_verified_selected_read=%d stock_decode=%s split_decode=%s", name, th, sha256.Sum256(a), sha256.Sum256(b), len(h.frames), v.stockSparse, v.selectedFrames, len(published), v.total, v.selected, v.raw, v.stockRead, v.splitRead, v.stockTime, v.splitTime)
	}
}
func TestBacklogSplit298(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_298_ROOT")
	a := pred91Read(t, filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	b := pred91Read(t, filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	t.Run("source", func(t *testing.T) { split298Panel(t, "source", a, b) })
	t.Run("elf", func(t *testing.T) {
		a := pred91ELF(t, filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"), ".go.type")
		b := pred91ELF(t, filepath.Join(root, "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3"), ".go.type")
		split298Panel(t, "elf", a, b)
	})
	for _, n := range []string{"hiredis", "versioned"} {
		t.Run(n, func(t *testing.T) {
			a := pred91Read(t, "/tmp/zs283-corpus/"+n+"-l1.pack")
			b := pred91Read(t, "/tmp/zs283-corpus/"+n+"-l9.pack")
			split298Panel(t, n, a, b)
		})
	}
	t.Run("controlled-mixed", func(t *testing.T) {
		p := pred91Read(t, "/tmp/zs235-corpus/source-default.zst")
		v := bytes.Clone(a)
		for i := 1; i <= 8; i++ {
			off := i * len(v) / 10
			copy(v[off:off+65536], p[i*65536:(i+1)*65536])
		}
		split298Panel(t, "controlled-mixed", a, v)
	})
}
