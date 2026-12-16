package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type ma4174Fixture struct {
	ID, Version, Side, Sha256 string
	Bytes                     int
}

func ma4174Load(t *testing.T, path string, f ma4174Fixture) ([]byte, []ma4158Body) {
	t.Helper()
	raw, e := os.ReadFile(path)
	mustOK(t, e)
	sum := sha256.Sum256(raw)
	if len(raw) != f.Bytes || hex.EncodeToString(sum[:]) != f.Sha256 {
		t.Fatal("wrong package bytes", f)
	}
	pe, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
	mustOK(t, e)
	source := &repCLclrSource{r: bytes.NewReader(raw), size: int64(len(raw)), lo: -1}
	items, e := repCLcompactFindBodiesAt(pe, source, true)
	mustOK(t, e)
	sort.Slice(items, func(i, j int) bool { return items[i].Body.Off < items[j].Body.Off })
	var rows []ma4158Body
	var end int64
	for _, r := range items {
		x := r.Body
		if r.Opaque || x.Off < end {
			continue
		}
		if x.Off < 0 || x.Off >= x.End || x.End > int64(len(raw)) {
			t.Fatal("invalid method extent")
		}
		rows = append(rows, ma4158Body{x, raw[x.Off:x.End]})
		end = x.End
	}
	if len(rows) < 100 {
		t.Fatal("insufficient real methods")
	}
	return raw, rows
}

func ma4174Clip(dst []xdOp, base []xdOp, begin, end int64, cur *int, target []byte) []xdOp {
	for *cur < len(base) && base[*cur].tpos+base[*cur].n <= begin {
		(*cur)++
	}
	for j := *cur; j < len(base) && base[j].tpos < end; j++ {
		z := base[j]
		lo, hi := max(z.tpos, begin), min(z.tpos+z.n, end)
		if lo >= hi {
			continue
		}
		if z.base < 0 {
			z.lit = target[lo:hi]
		} else {
			z.off += lo - z.tpos
		}
		z.tpos, z.n = lo, hi-lo
		dst = append(dst, z)
	}
	return dst
}

func ma4174Price(v []xdOp) int64 {
	p := int64(0)
	for _, o := range v {
		p += 5
		if o.base < 0 {
			p += o.n
		}
	}
	return p
}

func ma4174ClipOnly(control []xdOp, rows []ma4158Body, target []byte) []xdOp {
	var out []xdOp
	var cursor int
	var prev int64
	for _, r := range rows {
		out = ma4174Clip(out, control, prev, r.body.Off, &cursor, target)
		out = ma4174Clip(out, control, r.body.Off, r.body.End, &cursor, target)
		prev = r.body.End
	}
	return ma4174Clip(out, control, prev, int64(len(target)), &cursor, target)
}
func ma4174Match(t *testing.T, old, new []ma4158Body, control []xdOp, target []byte, normalize bool) ([]xdOp, int, int) {
	index := map[[32]byte][]int{}
	for i, a := range old {
		k := a.raw
		if normalize {
			k, _, _ = ma4158Extract(t, a, true)
		}
		d := sha256.Sum256(k)
		index[d] = append(index[d], i)
	}
	var ops []xdOp
	var cur int
	var prev int64
	var found, kept int
	add := func(r ma4158Body, o ma4158Body) []xdOp {
		var p []xdOp
		var start, gap int
		putLit := func(a, b int) {
			if a < b {
				p = append(p, xdOp{tpos: r.body.Off + int64(a), n: int64(b - a), base: -1, lit: r.raw[a:b]})
			}
		}
		for start < len(r.raw) {
			if r.raw[start] != o.raw[start] {
				start++
				continue
			}
			end := start + 1
			for end < len(r.raw) && r.raw[end] == o.raw[end] {
				end++
			}
			if end-start >= int(xdMinCopy) {
				putLit(gap, start)
				p = append(p, xdOp{tpos: r.body.Off + int64(start), n: int64(end - start), base: 0, off: o.body.Off + int64(start)})
				gap = end
			}
			start = end
		}
		putLit(gap, len(r.raw))
		return p
	}
	for _, r := range new {
		ops = ma4174Clip(ops, control, prev, r.body.Off, &cur, target)
		baseline := ma4174Clip(nil, control, r.body.Off, r.body.End, &cur, target)
		k := r.raw
		if normalize {
			k, _, _ = ma4158Extract(t, r, true)
		}
		m := index[sha256.Sum256(k)]
		next := baseline
		if len(m) > 0 {
			found++
			// Try nearest earlier-offset body, plus the first match. Bound candidate fanout.
			j := sort.Search(len(m), func(j int) bool { return old[m[j]].body.Off >= r.body.Off })
			for _, i := range []int{0, max(0, j-1), min(len(m)-1, j)} {
				o := old[m[i]]
				q := o.raw
				if normalize {
					q, _, _ = ma4158Extract(t, o, true)
				}
				if !bytes.Equal(k, q) {
					t.Fatal("shape digest collision")
				}
				if cand := add(r, o); ma4174Price(cand) < ma4174Price(next) {
					next = cand
				}
			}
			if ma4174Price(next) < ma4174Price(baseline) {
				kept++
			}
		}
		ops = append(ops, next...)
		prev = r.body.End
	}
	ops = ma4174Clip(ops, control, prev, int64(len(target)), &cur, target)
	return ops, found, kept
}

func TestMA4174CrossVersionCLR(t *testing.T) {
	root := os.Getenv("MA4138_ROOT")
	load := func(name string) []ma4174Fixture {
		b, e := os.ReadFile(filepath.Join(root, name, "manifest.json"))
		mustOK(t, e)
		var f []ma4174Fixture
		mustOK(t, json.Unmarshal(b, &f))
		return f
	}
	first := load("ma4138")
	second := load("ma4174")
	for i, a := range first {
		b := second[i]
		if a.ID != b.ID {
			t.Fatal("fixture order")
		}
		t.Run(a.ID, func(t *testing.T) {
			older, oldRows := ma4174Load(t, filepath.Join(root, "ma4138", "data", a.ID+".dll"), a)
			newer, newRows := ma4174Load(t, filepath.Join(root, "ma4174", "data", b.ID+".dll"), b)
			if b.Side == "old" {
				older, newer = newer, older
				oldRows, newRows = newRows, oldRows
			}
			control := df16Match(t, [][]byte{older}, newer)
			src := df16Srcs([][]byte{older})
			sum := sha256.Sum256(newer)
			p := xdEncOpts{span: 256 << 10, program: 512 << 10, coding: true, resid: true, demote: true}
			standalone, oldStored := len(ma4138Compressed(t, newer)), len(ma4138Compressed(t, older))
			for _, opt := range []string{"generic", "clipped-control", "raw-method", "normalized-method"} {
				o := control
				f, m := 0, 0
				if opt == "clipped-control" {
					o = ma4174ClipOnly(control, newRows, newer)
				} else if opt != "generic" {
					o, f, m = ma4174Match(t, oldRows, newRows, control, newer, opt == "normalized-method")
				}
				data, refs, _, e := xdEncodeFramed(src, o, newer, sum, p.span, p.program, p)
				mustOK(t, e)
				out, e := df16EngineDecode(data, [][]byte{older})
				mustOK(t, e)
				if !bytes.Equal(newer, out) {
					t.Fatal("full original DLL bytes changed", opt)
				}
				pin := 0
				if len(refs) > 0 {
					pin = oldStored
				}
				t.Logf("MA4174 family=%s mode=%s bodies=%d exact_shape=%d selected=%d ops=%d base_refs=%d encoded=%d separate=%d full_base_price=%d program_sha=%s",
					a.ID, opt, len(newRows), f, m, len(o), len(refs), len(data), standalone, pin, fmt.Sprintf("%x", sha256.Sum256(data)))
			}
			t.Logf("MA4174 exact: %s all full DLLs without execution", a.ID)
		})
	}
}
