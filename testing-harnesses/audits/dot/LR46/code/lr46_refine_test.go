package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

// This experimental raw-layout test models the first two post-leading bits.
// The length stream is the unmodified production NRC stream. Refinement
// conditions are deliberately small and trained only on frozen fit rows.
const l46RC = 96

type l46Refine struct {
	count     [l46RC][2]uint32
	tab       [l46RC]*ncNumcore_ransTab
	bankBytes int
}

func l46Ctx(bit, length int, e uint8, prev int) int {
	k := int(e>>4)*8 + min((length-1)/4, 7)
	if bit == 0 {
		return k
	}
	return 32 + 2*k + prev
}
func l46FitRefine(fit []l46Pair, width int) map[string]*l46Refine {
	out := map[string]*l46Refine{}
	for _, p := range fit {
		m := out[p.dt]
		if m == nil {
			m = &l46Refine{}
			out[p.dt] = m
		}
		w := p.d.Width()
		for off := 0; off < len(p.left); off += width {
			end := min(len(p.left), off+width)
			pred := p.left[off:end]
			res := ncNumcoreMakeResidual(ncNumcoreRKey, w, p.right[off:end], pred)
			ex, _ := ncNumcoreExps(p.d, pred)
			for i, e := range ex {
				x := ncNumcoreLE(res, w, i)
				l := ncNumcoreBitlen(x)
				prev := 0
				for j := 0; j < min(2, l-1); j++ {
					ctx := l46Ctx(j, l, e, prev)
					prev = int((x >> uint(l-2-j)) & 1)
					m.count[ctx][prev]++
				}
			}
		}
	}
	for _, m := range out {
		hdr := []byte{1, 2}
		for i, row := range m.count {
			// No need for an explicit table on entirely unseen binary contexts.
			if row[0]+row[1] == 0 {
				def := []uint16{2048, 2048}
				m.tab[i], _ = ncNumcore_newTab(def)
				hdr = append(hdr, 0)
			} else {
				f := ncNumcore_normFreqs([]uint32{1 + row[0], 1 + row[1]})
				m.tab[i], _ = ncNumcore_newTab(f)
				hdr = binary.AppendUvarint(hdr, uint64(f[0]))
			}
		}
		m.bankBytes = len(hdr) + 32
	}
	return out
}

func (m *l46Refine) pack(dt ncNumcoreDType, pred, res []byte, ready l46Ready) ([]byte, error) {
	w := dt.Width()
	ex, eb := ncNumcoreExps(dt, pred)
	if eb != ready.eb {
		return nil, ncNumcoreErrCorrupt
	}
	rl, k := binary.Uvarint(ready.stream)
	if k <= 0 || int(rl) > len(ready.stream)-k {
		return nil, ncNumcoreErrCorrupt
	}
	stem := ready.stream[k : len(ready.stream)-int(rl)]
	var raw []byte
	var acc uint64
	var bits uint
	var sy, ctx []uint8
	for i, e := range ex {
		x := ncNumcoreLE(res, w, i)
		l := ncNumcoreBitlen(x)
		prev := 0
		if l <= 1 {
			continue
		}
		n := min(2, l-1)
		for j := 0; j < n; j++ {
			c := l46Ctx(j, l, e, prev)
			prev = int((x >> uint(l-2-j)) & 1)
			sy = append(sy, uint8(prev))
			ctx = append(ctx, uint8(c))
		}
		keep := uint(l - 1 - n)
		acc |= uint64(x&((1<<keep)-1)) << bits
		bits += keep
		for bits >= 8 {
			raw = append(raw, byte(acc))
			acc >>= 8
			bits -= 8
		}
	}
	if bits > 0 {
		raw = append(raw, byte(acc))
	}
	rans := ncNumcore_newRansEnc()
	for i := len(sy) - 1; i >= 0; i-- {
		t := m.tab[ctx[i]]
		rans.put(i&1, uint32(t.freq[sy[i]]), uint32(t.start[sy[i]]))
	}
	out := binary.AppendUvarint(nil, uint64(len(raw)))
	out = append(out, stem...)
	out = append(out, rans.finish()...)
	out = append(out, raw...)
	return out, nil
}
func (m *l46Refine) unpack(dt ncNumcoreDType, pred []byte, c ncNumcore_nrcCfg, eb int, tabs []*ncNumcore_ransTab, p []byte) ([]byte, error) {
	w := dt.Width()
	ex, expected := ncNumcoreExps(dt, pred)
	if expected != eb {
		return nil, ncNumcoreErrCorrupt
	}
	rl, k := binary.Uvarint(p)
	if k <= 0 || rl > uint64(len(p)-k) {
		return nil, ncNumcoreErrCorrupt
	}
	codes, kn, e := ncNumcore_newRansDec(p[k:])
	if e != nil {
		return nil, e
	}
	k += kn
	ref, kn, e := ncNumcore_newRansDec(p[k:])
	if e != nil {
		return nil, e
	}
	k += kn
	if rl != uint64(len(p)-k) {
		return nil, ncNumcoreErrCorrupt
	}
	raw := p[k:]
	var bp uint
	pos := 0
	residual := make([]byte, len(pred))
	for i, e := range ex {
		l, err := codes.get(i&1, tabs[ncNumcore_nrcCtx(c, e)])
		if err != nil {
			return nil, err
		}
		if c.shift {
			l -= int(e)
		}
		if l < 0 || l > 8*w {
			return nil, ncNumcoreErrCorrupt
		}
		if l == 0 {
			continue
		}
		x := uint32(1) << uint(l-1)
		n := min(2, l-1)
		prev := 0
		for j := 0; j < n; j++ {
			a, err := ref.get(pos&1, m.tab[l46Ctx(j, l, e, prev)])
			if err != nil {
				return nil, err
			}
			x |= uint32(a) << uint(l-2-j)
			prev = a
			pos++
		}
		keep := uint(l - 1 - n)
		if bp+keep > uint(len(raw))*8 {
			return nil, ncNumcoreErrCorrupt
		}
		if keep > 0 {
			i := int(bp >> 3)
			var v uint64
			if i+8 <= len(raw) {
				v = binary.LittleEndian.Uint64(raw[i:])
			} else {
				for j := 0; i+j < len(raw); j++ {
					v |= uint64(raw[i+j]) << (8 * uint(j))
				}
			}
			x |= uint32((v >> (bp & 7)) & ((1 << keep) - 1))
			bp += keep
		}
		ncNumcorePutLE(residual, w, i, x)
	}
	return residual, nil
}
func l46NativeTabs(native []byte, p l46Ready) ([]*ncNumcore_ransTab, error) {
	pos := 2
	out := make([]*ncNumcore_ransTab, p.c.nc)
	for i := range out {
		f, n, e := ncNumcore_readFreqs(native[pos:], ncNumcoreNRCSyms)
		if e != nil {
			return nil, e
		}
		pos += n
		out[i], e = ncNumcore_newTab(f)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
func TestLR46Refinement(t *testing.T) {
	fit, held := l46Pairs(t, os.Getenv("LR46_CORPUS"))
	for _, width := range []int{4096, 16384, 65536} {
		model := l46FitRefine(fit, width)
		type acc struct{ NativeRKey, RefinedRKey, HybridBest, Best, Blocks, Win, Useful, Raw int }
		summary := map[string]*acc{}
		for _, p := range held {
			st := summary[p.tech]
			if st == nil {
				st = &acc{}
				summary[p.tech] = st
			}
			w := p.d.Width()
			bank := model[p.dt]
			if bank == nil {
				t.Fatal("missing refine train dtype")
			}
			compact := bank.compact()
			for off := 0; off < len(p.left); off += width {
				end := min(len(p.left), off+width)
				pred, target := p.left[off:end], p.right[off:end]
				res := ncNumcoreMakeResidual(ncNumcoreRKey, w, target, pred)
				stock := ncNumcoreNRCEncode(p.d, res, pred)
				rd, e := l46Prepare(stock)
				if e != nil {
					t.Fatal(e)
				}
				pkt, e := bank.pack(p.d, pred, res, rd)
				if e != nil {
					t.Fatal(e)
				}
				tabs, e := l46NativeTabs(stock, rd)
				if e != nil {
					t.Fatal(e)
				}
				got, e := bank.unpack(p.d, pred, rd.c, rd.eb, tabs, pkt)
				rep, re := compact.unpack(p.d, pred, rd, pkt)
				if re != nil || !bytes.Equal(rep, res) {
					t.Fatalf("compact replay differs: %v", re)
				}
				if _, re = compact.unpack(p.d, pred, rd, pkt[:len(pkt)-1]); re == nil {
					t.Fatal("compact accepted truncation")
				}

				if e != nil || !bytes.Equal(got, res) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, w, got, pred), target) {
					t.Fatalf("refine replay %s %d: %v", p.tech, off, e)
				}
				if _, e = bank.unpack(p.d, pred, rd.c, rd.eb, tabs, pkt[:len(pkt)-1]); e == nil {
					t.Fatal("truncated refinement accepted")
				}
				novel := len(pkt) + (len(stock) - len(rd.stream))
				native := len(stock)
				base := min(native, len(target), len(ncNumcore_deflateBytes(target)))
				if z, ok := ncNumcoreFPEEncode(p.d, target); ok {
					base = min(base, len(z))
				}
				ex, eb := ncNumcoreExps(p.d, pred)
				for _, transform := range []ncNumcoreResidual{ncNumcoreRKey, ncNumcoreRXor, ncNumcoreRSub} {
					q := ncNumcoreMakeResidual(transform, w, target, pred)
					for _, c := range l46Configs {
						base = min(base, len(ncNumcore_nrcEncodeCfg(c, w, q, ex, eb, len(ex))))
					}
				}
				st.Raw += len(target)
				st.NativeRKey += native
				st.RefinedRKey += novel
				st.HybridBest += min(novel, base) + 1
				st.Best += base
				st.Blocks++
				if novel < native {
					st.Win++
				}
				if novel+1 < base {
					st.Useful++
				}
			}
		}
		for c, z := range summary {
			l46Log(t, map[string]any{"type": "refinement", "cohort": c, "width": width, "F16bank": model["F16"].bankBytes, "BF16bank": model["BF16"].bankBytes, "result": z})
		}
	}
}

func BenchmarkLR46RefinementDecode(b *testing.B) {
	fit, held := l46Pairs(b, os.Getenv("LR46_CORPUS"))
	for _, width := range []int{4096, 16384} {
		banks := l46FitRefine(fit, width)
		for _, cohort := range []string{"pythia-near", "smol-tuned"} {
			for _, p := range held {
				if p.tech != cohort || len(p.left) < width {
					continue
				}
				pred, target := p.left[:width], p.right[:width]
				r := ncNumcoreMakeResidual(ncNumcoreRKey, p.d.Width(), target, pred)
				stock := ncNumcoreNRCEncode(p.d, r, pred)
				tools, e := l46Prepare(stock)
				if e != nil {
					b.Fatal(e)
				}
				tabs, e := l46NativeTabs(stock, tools)
				if e != nil {
					b.Fatal(e)
				}
				bank := banks[p.dt]
				compact := bank.compact()
				pkt, e := bank.pack(p.d, pred, r, tools)
				if e != nil {
					b.Fatal(e)
				}
				for _, mode := range []string{"local-full", "local-prepared", "refinement-warm", "refinement-load-local", "compact-warm"} {
					b.Run(fmt.Sprintf("%s/%d/%s", cohort, width, mode), func(b *testing.B) {
						b.ReportAllocs()
						b.SetBytes(int64(width))
						for b.Loop() {
							var got []byte
							var e error
							switch mode {
							case "local-full":
								got, e = ncNumcoreNRCDecode(p.d, stock, pred, len(pred)/p.d.Width())
							case "local-prepared":
								got, e = l46NRCDecodeFlat(p.d, tools.stream, pred, len(pred)/p.d.Width(), tools.c, tools.eb, tools.flat)
							case "refinement-warm":
								got, e = bank.unpack(p.d, pred, tools.c, tools.eb, tabs, pkt)
							case "compact-warm":
								got, e = compact.unpack(p.d, pred, tools, pkt)
							case "refinement-load-local":
								var local []*ncNumcore_ransTab
								local, e = l46NativeTabs(stock, tools)
								if e == nil {
									got, e = bank.unpack(p.d, pred, tools.c, tools.eb, local, pkt)
								}
							}
							if e != nil || !bytes.Equal(got, r) {
								b.Fatal("body mismatch")
							}
						}
					})
				}
				break
			}
		}
	}
}
