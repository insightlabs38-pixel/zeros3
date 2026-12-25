package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type pred91Mode byte

const (
	pred91Raw pred91Mode = iota
	pred91Xor
	pred91Sub
	pred91Selective
	pred91Right
	pred91Dual
)

type pred91Span struct {
	base         int
	off, n, tpos int64
}
type pred91Record struct {
	payload     []byte
	predicted   []pred91Span
	transformed int
}

func pred91Eligible(ops []xdOp, base [][]byte) []pred91Span {
	out := make([]pred91Span, len(ops))
	last, shift := -1, int64(0)
	for i, o := range ops {
		out[i].base = -1
		if o.base >= 0 {
			last, shift = o.base, o.off-o.tpos
			continue
		}
		off := o.tpos + shift
		if last >= 0 && off >= 0 && off <= int64(len(base[last])) && o.n <= int64(len(base[last]))-off {
			out[i] = pred91Span{last, off, o.n, o.tpos}
		}
	}
	return out
}
func pred91Next(ops []xdOp, base [][]byte) []pred91Span {
	out := make([]pred91Span, len(ops))
	next, shift := -1, int64(0)
	for i := len(ops) - 1; i >= 0; i-- {
		o := ops[i]
		out[i].base = -1
		if o.base >= 0 {
			next, shift = o.base, o.off-o.tpos
			continue
		}
		off := o.tpos + shift
		if next >= 0 && off >= 0 && off <= int64(len(base[next])) && o.n <= int64(len(base[next]))-off {
			out[i] = pred91Span{next, off, o.n, o.tpos}
		}
	}
	return out
}
func pred91Transform(lit []byte, p pred91Span, base [][]byte, xor bool) []byte {
	v := bytes.Clone(lit)
	for j, b := range v {
		if xor {
			v[j] = b ^ base[p.base][p.off+int64(j)]
		} else {
			v[j] = b - base[p.base][p.off+int64(j)]
		}
	}
	return v
}

// Each literal can use its preceding or following native COPY diagonal.
// Price each local trial with the actual independent DEFLATE coder; this is
// just a predictor admission heuristic, and whole-frame static cost decides.
func pred91DualChoice(lit []byte, left, right pred91Span, base [][]byte) (byte, []byte) {
	if len(lit) < 32 {
		return 0, lit
	}
	bestPrice := xdDeflateLen(lit, 1)
	if bestPrice <= 2 {
		return 0, lit
	}
	code := byte(0)
	best := lit
	for i, p := range []pred91Span{left, right} {
		if p.base < 0 {
			continue
		}
		for j := 0; j < 2; j++ {
			v := pred91Transform(lit, p, base, j == 1)
			cost := xdDeflateLen(v, 1) + 1
			if cost < bestPrice {
				bestPrice = cost
				best = v
				code = byte(i*2 + j + 1)
			}
		}
	}
	return code, best
}
func pred91Encode(ops []xdOp, base [][]byte, mode pred91Mode) pred91Record {
	transformed := slices.Clone(ops)
	eligible := pred91Eligible(ops, base)
	next := pred91Next(ops, base)
	nlit := 0
	for _, o := range ops {
		if o.base < 0 {
			nlit++
		}
	}
	mask := make([]byte, (nlit+7)/8)
	if mode == pred91Dual {
		mask = make([]byte, nlit)
	}
	index := 0
	var result pred91Record
	for i, o := range transformed {
		if o.base >= 0 {
			continue
		}
		p := eligible[i]
		if mode == pred91Right {
			p = next[i]
		}
		if mode == pred91Dual {
			code, v := pred91DualChoice(o.lit, p, next[i], base)
			mask[index] = code
			if code != 0 {
				if code >= 3 {
					p = next[i]
				}
				transformed[i].lit = v
				result.predicted = append(result.predicted, p)
				result.transformed += len(v)
			}
			index++
			continue
		}
		apply := mode != pred91Raw && p.base >= 0
		if apply && mode == pred91Selective {
			same := 0
			for j, b := range o.lit {
				if b == base[p.base][p.off+int64(j)] {
					same++
				}
			}
			apply = len(o.lit) >= 8 && same >= len(o.lit)/4
		}
		if apply {
			mask[index/8] |= 1 << uint(index%8)
			v := bytes.Clone(o.lit)
			for j, b := range v {
				if mode == pred91Xor {
					v[j] = b ^ base[p.base][p.off+int64(j)]
				} else {
					v[j] = b - base[p.base][p.off+int64(j)]
				}
			}
			transformed[i].lit = v
			result.predicted = append(result.predicted, p)
			result.transformed += len(v)
		}
		index++
	}
	// One explicit research tag; optional fixed literal-ordinal bitmap, including its encoded length.
	// Not a native format. Static program payload remains independently parseable.
	result.payload = append(result.payload, byte(mode))
	if mode == pred91Selective || mode == pred91Dual {
		result.payload = binary.AppendUvarint(result.payload, uint64(len(mask)))
		result.payload = append(result.payload, mask...)
	}
	e := scEncoders.Get().(*scEncoder)
	result.payload = append(result.payload, e.program(nil, transformed, len(base))...)
	scEncoders.Put(e)
	return result
}
func pred91Decode(h *xdHeader, f xdFrame, record []byte, base [][]byte) ([]byte, []pred91Span, error) {
	if len(record) == 0 {
		return nil, nil, fmt.Errorf("empty record")
	}
	mode := pred91Mode(record[0])
	record = record[1:]
	if mode > pred91Dual {
		return nil, nil, fmt.Errorf("unknown mode")
	}
	var mask []byte
	if mode == pred91Selective || mode == pred91Dual {
		n, k := binary.Uvarint(record)
		if k <= 0 || n > uint64(len(record)-k) {
			return nil, nil, fmt.Errorf("bitmap")
		}
		mask = record[k : k+int(n)]
		record = record[k+int(n):]
	}
	p := scLower(h, f, record)
	if p == nil {
		return nil, nil, fmt.Errorf("native static lower")
	}
	ops := p.ops(nil, f.tpos, f.tpos+f.span, len(p.rel))
	eligible := pred91Eligible(ops, base)
	next := pred91Next(ops, base)
	out := make([]byte, 0, f.span)
	var predictions []pred91Span
	index := 0
	for i, o := range ops {
		if o.base >= 0 {
			data := base[o.base][o.off : o.off+o.n]
			if o.res != nil {
				for j, b := range data {
					out = append(out, b+o.res[j])
				}
			} else {
				out = append(out, data...)
			}
			continue
		}
		q := eligible[i]
		xor := mode == pred91Xor
		if mode == pred91Right {
			q = next[i]
		}
		apply := mode != pred91Raw && q.base >= 0
		if mode == pred91Selective {
			if index/8 >= len(mask) {
				return nil, nil, fmt.Errorf("short bitmap")
			}
			apply = mask[index/8]&(1<<uint(index%8)) != 0
			if apply && q.base < 0 {
				return nil, nil, fmt.Errorf("unavailable prediction")
			}
		}
		if mode == pred91Dual {
			if index >= len(mask) || mask[index] > 4 {
				return nil, nil, fmt.Errorf("dual selector")
			}
			code := mask[index]
			apply = code != 0
			xor = code == 2 || code == 4
			if code >= 3 {
				q = next[i]
			}
			if apply && q.base < 0 {
				return nil, nil, fmt.Errorf("missing dual predictor")
			}
		}
		if apply {
			for j, b := range o.lit {
				if xor {
					out = append(out, b^base[q.base][q.off+int64(j)])
				} else {
					out = append(out, b+base[q.base][q.off+int64(j)])
				}
			}
			predictions = append(predictions, q)
		} else {
			out = append(out, o.lit...)
		}
		index++
	}
	if mode == pred91Selective && len(mask) != (index+7)/8 {
		return nil, nil, fmt.Errorf("bitmap length")
	}
	if mode == pred91Dual && len(mask) != index {
		return nil, nil, fmt.Errorf("dual selector length")
	}
	if int64(len(out)) != f.span {
		return nil, nil, fmt.Errorf("span")
	}
	return out, predictions, nil
}
func pred91Pages(spans []pred91Span, lo, hi int64) map[[2]int64]bool {
	m := map[[2]int64]bool{}
	for _, s := range spans {
		start, end := max(s.tpos, lo), min(s.tpos+s.n, hi)
		if end <= start {
			continue
		}
		off := s.off + start - s.tpos
		endOff := off + end - start - 1
		for p := off >> 16; p <= endOff>>16; p++ {
			m[[2]int64{int64(s.base), p}] = true
		}
	}
	return m
}
func pred91Cost(t *testing.T, name string, a, b []byte) {
	t.Helper()
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	ops := xdFromDw(x.Match(b))
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, refs, e := xdEncodeOpsPol([]xdSrc{src}, ops, b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	// Actual stock publication may choose static, LZRC or DEFLATE per frame.
	pol := AuthPolicy{Tier: "cold"}
	blob = pol.xdPublish(blob, []xdSrc{src}, 0, 0)
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		t.Fatal("native header", e, more)
	}
	var base [][]byte
	if len(refs) > 0 {
		base = [][]byte{a}
	}
	var totals [6]int64
	var changed, lit, totalLit, xorChosen, subChosen, selectChosen, rightChosen, dualChosen int
	var pageBefore, pageAfter, rangeBefore, rangeAfter int64
	var rebuilt []byte
	bestEnvelope := int64(len(blob))
	var bestGrowth int64
	for i, f := range h.frames {
		p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
		if e != nil {
			t.Fatal("native lower", e)
		}
		fops := p.ops(nil, f.tpos, f.tpos+f.span, len(p.rel))
		var copies []pred91Span
		for _, o := range fops {
			if o.base < 0 {
				totalLit += len(o.lit)
			} else {
				copies = append(copies, pred91Span{o.base, o.off, o.n, o.tpos})
			}
		}
		var best pred91Record
		bestLen := f.plen
		for mode := pred91Raw; mode <= pred91Dual; mode++ {
			r := pred91Encode(fops, base, mode)
			totals[mode] += int64(len(r.payload))
			decoded, got, e := pred91Decode(&h, f, r.payload, base)
			if e != nil || !slices.Equal(got, r.predicted) || !bytes.Equal(decoded, b[f.tpos:f.tpos+f.span]) {
				t.Fatal("exact transformed decode", name, i, mode, e)
			}
			l := int64(len(r.payload))
			// Charge length varint change too; the native header already carries mode.
			l += int64(len(binary.AppendUvarint(nil, uint64(l))) - len(binary.AppendUvarint(nil, uint64(f.plen))))
			if mode != pred91Raw && l < bestLen {
				best, bestLen = r, l
			}
		}
		if best.payload != nil {
			changed++
			bestEnvelope += bestLen - f.plen
			lit += best.transformed
			switch pred91Mode(best.payload[0]) {
			case pred91Xor:
				xorChosen++
			case pred91Sub:
				subChosen++
			case pred91Selective:
				selectChosen++
			case pred91Right:
				rightChosen++
			case pred91Dual:
				dualChosen++
			}
			bestGrowth += int64(len(best.predicted))
			decoded, _, e := pred91Decode(&h, f, best.payload, base)
			if e != nil {
				t.Fatal(e)
			}
			rebuilt = append(rebuilt, decoded...)
		} else {
			r := pred91Encode(fops, base, pred91Raw)
			decoded, _, e := pred91Decode(&h, f, r.payload, base)
			if e != nil {
				t.Fatal(e)
			}
			rebuilt = append(rebuilt, decoded...)
		}
		all := append(slices.Clone(copies), best.predicted...)
		pageBefore += int64(len(pred91Pages(copies, f.tpos, f.tpos+f.span)))
		pageAfter += int64(len(pred91Pages(all, f.tpos, f.tpos+f.span)))
		for lo := f.tpos; lo < f.tpos+f.span; lo += 64 << 10 {
			hi := min(lo+4096, f.tpos+f.span)
			rangeBefore += int64(len(pred91Pages(copies, lo, hi)))
			rangeAfter += int64(len(pred91Pages(all, lo, hi)))
		}
	}
	if sha256.Sum256(rebuilt) != sha256.Sum256(b) || !bytes.Equal(rebuilt, b) {
		t.Fatal("whole digest")
	}
	t.Logf("family=%s base=%d target=%d frames=%d native=%d static_tagged=%d xor=%d sub=%d selective=%d right=%d dual=%d best_envelope=%d changed=%d xor_frames=%d sub_frames=%d selective_frames=%d right_frames=%d dual_frames=%d literal_total=%d predicted_bytes=%d predicted_ops=%d full_base_pages=%d->%d sample_4k_lazy_base_pages=%d->%d", name, len(a), len(b), len(h.frames), len(blob), totals[0], totals[1], totals[2], totals[3], totals[4], totals[5], bestEnvelope, changed, xorChosen, subChosen, selectChosen, rightChosen, dualChosen, totalLit, lit, bestGrowth, pageBefore, pageAfter, rangeBefore, rangeAfter)
}
func pred91Read(t *testing.T, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func pred91ELF(t *testing.T, path, section string) []byte {
	t.Helper()
	f, e := elf.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := f.Section(section)
	if s == nil {
		t.Fatal("missing section", section)
	}
	b, e := s.Data()
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func pred91Directory(t *testing.T, a, b, ext string, capBytes int) ([]byte, []byte) {
	t.Helper()
	var paths []string
	filepath.WalkDir(a, func(p string, d fs.DirEntry, e error) error {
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
	slices.Sort(paths)
	var left, right []byte
	for _, p := range paths {
		x, y := pred91Read(t, filepath.Join(a, p)), pred91Read(t, filepath.Join(b, p))
		if len(left)+len(x) > capBytes || len(right)+len(y) > capBytes {
			break
		}
		left = append(left, x...)
		right = append(right, y...)
	}
	if len(left) == 0 || len(right) == 0 {
		t.Fatal("empty shared input")
	}
	t.Logf("paired paths=%d source=%x target=%x", len(paths), sha256.Sum256(left), sha256.Sum256(right))
	return left, right
}
func TestBacklogPred91(t *testing.T) {
	root := os.Getenv("ZEROS3_PRED91_ROOT")
	revisions := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for i := 1; i < len(revisions); i++ {
		a, b := revisions[i-1], revisions[i]
		t.Run(fmt.Sprintf("source-%d", i), func(t *testing.T) {
			pred91Cost(t, "Go-source", pred91Read(t, filepath.Join(root, "wholetrace47/corpus", a+".go.txt")), pred91Read(t, filepath.Join(root, "wholetrace47/corpus", b+".go.txt")))
		})
		t.Run(fmt.Sprintf("type-%d", i), func(t *testing.T) {
			pred91Cost(t, "ELF-type", pred91ELF(t, filepath.Join(root, "exe71", a, "zeros3"), ".go.type"), pred91ELF(t, filepath.Join(root, "exe71", b, "zeros3"), ".go.type"))
		})
	}
	for _, family := range []struct{ name, base, target, ext string }{
		{"gateway", "ref72-structured/gateway-crd/01", "ref72-structured/gateway-crd/05", ".yaml"},
		{"cldr", "ref64-structured/cldr-dates/01", "ref64-structured/cldr-dates/02", ".json"},
	} {
		t.Run(family.name, func(t *testing.T) {
			a, b := pred91Directory(t, filepath.Join(root, family.base), filepath.Join(root, family.target), family.ext, 4<<20)
			pred91Cost(t, family.name, a, b)
		})
	}
}
