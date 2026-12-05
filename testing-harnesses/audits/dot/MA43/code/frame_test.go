package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type ma43Input struct {
	s   []xdSrc
	t   []byte
	ops []xdOp
}

func ma43Fixture(t testing.TB, name string) ma43Input {
	t.Helper()
	if name == "diagonal" || name == "detours" {
		r := rand.New(rand.NewSource(430701))
		s := make([]byte, 512<<10)
		r.Read(s)
		target := append([]byte(nil), s...)
		var ops []xdOp
		for at := 0; at < len(target); at += 4096 {
			end := min(len(target), at+4096)
			p, q := at+2048, at+2144
			ops = append(ops, xdOp{tpos: int64(at), n: 2048, base: 0, off: int64(at)})
			pick := p
			if name == "detours" {
				pick = (at + 12345) % (len(s) - 32)
			}
			copy(target[p:p+32], s[pick:pick+32])
			target[p+47] ^= 0x39
			ops = append(ops, xdOp{tpos: int64(p), n: 32, base: 0, off: int64(pick)})
			ops = append(ops, xdOp{tpos: int64(p + 32), n: 64, base: -1, lit: target[p+32 : q]})
			ops = append(ops, xdOp{tpos: int64(q), n: int64(end - q), base: 0, off: int64(q)})
		}
		return ma43Input{[]xdSrc{{sha256.Sum256(s), s}}, target, ops}
	}
	dir := os.Getenv("MA43_FIXTURES")
	base, e := os.ReadFile(filepath.Join(dir, name+".base"))
	if e != nil {
		t.Fatal(e)
	}
	tgt, e := os.ReadFile(filepath.Join(dir, name+".target"))
	if e != nil {
		t.Fatal(e)
	}
	idx, e := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	ops := xdFromDw(idx.Match(tgt))
	return ma43Input{[]xdSrc{{sha256.Sum256(base), base}}, tgt, ops}
}
func ma43Options(on string) xdEncOpts {
	o := xdEncOpts{span: 128 << 10, program: 48 << 10, resid: true, coding: true}
	switch on {
	case "off":
	case "residual":
		o.demote = true
	case "dict":
		o.demote = true
		o.dict = true
	case "window":
		o.demote = true
		o.dict = true
		o.dictWindow = true
	case "alternate":
		o.demote = true
		o.dict = true
		o.altSpan = 256 << 10
		o.altProgram = 64 << 10
	default:
		panic(on)
	}
	return o
}
func ma43Reconstruct(blob []byte, q ma43Input) (xdHeader, []byte, error) {
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		return h, nil, fmt.Errorf("invalid header: %v", e)
	}
	s := make(map[[32]byte][]byte)
	for _, p := range q.s {
		s[p.sha] = p.data
	}
	dict := func(segs []xdDictSeg) ([]byte, error) {
		var d []byte
		for _, x := range segs {
			d = append(d, s[h.bases[x.base].SHA][x.off:x.off+x.n]...)
		}
		return d, nil
	}
	out := make([]byte, 0, h.size)
	for i, f := range h.frames {
		ops, e := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], dict)
		if e != nil {
			return h, nil, e
		}
		for _, o := range ops {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			b := s[h.bases[o.base].SHA][o.off : o.off+o.n]
			if o.res == nil {
				out = append(out, b...)
				continue
			}
			for j, v := range b {
				out = append(out, v+o.res[j])
			}
		}
	}
	return h, out, nil
}
func TestMA43Exact(t *testing.T) {
	for _, f := range []string{"diagonal", "detours", "lua", "engine"} {
		x := ma43Fixture(t, f)
		sum := sha256.Sum256(x.t)
		for _, mode := range []string{"off", "residual", "dict", "window", "alternate"} {
			enc, refs, e := xdEncodeOpsPol(x.s, x.ops, x.t, sum, ma43Options(mode))
			if e != nil || len(refs) != 1 {
				t.Fatalf("%s/%s encode: %v", f, mode, e)
			}
			h, out, e := ma43Reconstruct(enc, x)
			if e != nil || h.sha != sum || !bytes.Equal(out, x.t) {
				t.Fatalf("%s/%s exact: %v", f, mode, e)
			}
			var dict, resid int
			for _, p := range h.frames {
				if p.mode&xdModeDict != 0 {
					dict++
				}
				if p.mode&xdModeResid != 0 {
					resid++
				}
			}
			t.Logf("MA43 %s %s ops=%d frames=%d dict=%d residual=%d bytes=%d wire=%x", f, mode, len(x.ops), len(h.frames), dict, resid, len(enc), sha256.Sum256(enc))
		}
	}
}
func BenchmarkMA43Encode(b *testing.B) {
	for _, f := range []string{"diagonal", "detours", "lua", "engine"} {
		x := ma43Fixture(b, f)
		sum := sha256.Sum256(x.t)
		for _, mode := range []string{"off", "residual", "dict", "window", "alternate"} {
			o := ma43Options(mode)
			b.Run(f+"/"+mode, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, _, e := xdEncodeOpsPol(x.s, x.ops, x.t, sum, o); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
