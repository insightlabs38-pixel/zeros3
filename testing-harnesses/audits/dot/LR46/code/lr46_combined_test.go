package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

func l46SerializeTables(b map[string][]*l46Bank) []byte {
	out := binary.AppendUvarint([]byte{1, 1}, uint64(len(b)))
	var names []string
	for key := range b {
		names = append(names, key)
	}
	// Existing bank dictionaries are immutable; deterministic serialized-byte
	// order is important for accounting and sharing equal books.
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	for _, key := range names {
		models := b[key]
		out = binary.AppendUvarint(out, uint64(len(key)))
		out = append(out, key...)
		out = binary.AppendUvarint(out, uint64(len(models)))
		for _, m := range models {
			out = append(out, m.c.byte())
			out = binary.AppendUvarint(out, uint64(len(m.header)))
			out = append(out, m.header...)
		}
	}
	return append(out, make([]byte, 32)...) // price immutable authenticated identity
}

func l46OracleNRC(dt ncNumcoreDType, pred, target []byte) (w []byte, base int) {
	word := dt.Width()
	direct := min(len(target), len(ncNumcore_deflateBytes(target)))
	if f, ok := ncNumcoreFPEEncode(dt, target); ok {
		direct = min(direct, len(f))
	}
	e, eb := ncNumcoreExps(dt, pred)
	base = direct
	for _, tr := range []ncNumcoreResidual{ncNumcoreRKey, ncNumcoreRXor, ncNumcoreRSub} {
		res := ncNumcoreMakeResidual(tr, word, target, pred)
		for _, c := range l46Configs {
			p := ncNumcore_nrcEncodeCfg(c, word, res, e, eb, len(e))
			if tr == ncNumcoreRKey && (w == nil || len(p) < len(w)) {
				w = p
			}
			base = min(base, len(p))
		}
	}
	return
}

// Blend exact pooled lengths and conditioned refinement, checking every
// winning or losing admitted pooled refinement with an independent replay.
func TestLR46CombinedPortfolio(t *testing.T) {
	fit, held := l46Pairs(t, os.Getenv("LR46_CORPUS"))
	for _, width := range []int{4096, 16384, 65536} {
		global, group := l46Train(fit, width, false), l46Train(fit, width, true)
		ref := l46FitRefine(fit, width)
		type pairStats struct {
			Raw, Base, Global, Group, LocalRef int
			Windows                            int
			GlobalModes, GroupModes            [4]int
		}
		acc := map[string]*pairStats{}
		for _, p := range held {
			s := acc[p.tech]
			if s == nil {
				s = &pairStats{}
				acc[p.tech] = s
			}
			f := ref[p.dt]
			for off := 0; off < len(p.left); off += width {
				end := min(len(p.left), off+width)
				pred, target := p.left[off:end], p.right[off:end]
				w := p.d.Width()
				res := ncNumcoreMakeResidual(ncNumcoreRKey, w, target, pred)
				exact, base := l46OracleNRC(p.d, pred, target)
				rd, e := l46Prepare(exact)
				if e != nil {
					t.Fatal(e)
				}
				tabs, e := l46NativeTabs(exact, rd)
				if e != nil {
					t.Fatal(e)
				}
				pr, e := f.pack(p.d, pred, res, rd)
				if e != nil {
					t.Fatal(e)
				}
				back, e := f.unpack(p.d, pred, rd.c, rd.eb, tabs, pr)
				if e != nil || !bytes.Equal(back, res) {
					t.Fatalf("local refine portfolio verify %v", e)
				}
				refinelocal := len(exact) - len(rd.stream) + len(pr)
				s.Raw += end - off
				s.Base += base + 20
				s.LocalRef += min(base, refinelocal) + 21
				s.Windows++
				best := func(bs []*l46Bank) (int, int) {
					sz, mode := base, 0
					if refinelocal < sz {
						sz, mode = refinelocal, 2
					}
					for _, b := range bs {
						eb, stream := b.encode(p.d, pred, res)
						if stream == nil {
							continue
						}
						if v := len(stream) + 2; v < sz {
							sz, mode = v, 1
						} // index plus exponent-base
						pr, e := f.pack(p.d, pred, res, l46Ready{c: b.c, eb: eb, stream: stream})
						if e != nil {
							t.Fatal(e)
						}
						r, e := f.unpack(p.d, pred, b.c, eb, b.tabs, pr)
						if e != nil || !bytes.Equal(r, res) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, w, r, pred), target) {
							t.Fatalf("pooled refine portfolio verify %v", e)
						}
						if v := len(pr) + 2; v < sz {
							sz, mode = v, 3
						}
					}
					return sz + 21, mode
				}
				ng, gm := best(global[p.dt])
				nh, hm := best(group[p.dt+"/"+p.group])
				s.Global += ng
				s.Group += nh
				s.GlobalModes[gm]++
				s.GroupModes[hm]++
			}
		}
		for cohort, s := range acc {
			d := "F16"
			if cohort == "smol-tuned" {
				d = "BF16"
			}
			g, h := len(l46SerializeTables(l46Filter(global, d))), len(l46SerializeTables(l46Filter(group, d)))
			fmt.Printf("l46-combined width=%d cohort=%s raw=%d base=%d local_refine=%d global=%d group=%d glob_bank=%d group_bank=%d refine_bank=%d windows=%d global_modes=%v group_modes=%v\n", width, cohort, s.Raw, s.Base, s.LocalRef, s.Global, s.Group, g, h, ref[d].bankBytes, s.Windows, s.GlobalModes, s.GroupModes)
		}
	}
}
