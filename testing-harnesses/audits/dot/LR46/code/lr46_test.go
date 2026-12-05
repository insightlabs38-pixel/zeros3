package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type l46Slice struct {
	Tensor, Dtype, Cohort, File, Sha256 string
	Rows, Cols, N                       int
}
type l46Pair struct {
	left, right           []byte
	tech, group, dt, name string
	d                     ncNumcoreDType
}

func l46Read(dir, id string) (map[string]l46Slice, error) {
	b, e := os.ReadFile(filepath.Join(dir, id+".json"))
	if e != nil {
		return nil, e
	}
	var meta []l46Slice
	if e = json.Unmarshal(b, &meta); e != nil {
		return nil, e
	}
	out := map[string]l46Slice{}
	for _, x := range meta {
		out[x.Tensor+"#"+x.Cohort] = x
	}
	return out, nil
}
func l46Pairs(t testing.TB, dir string) (fit, held []l46Pair) {
	groups := []struct {
		a, b, name, cohort string
		fit                bool
	}{{"p1", "p2", "pythia-fit", "fit", true}, {"p2", "p3", "pythia-near", "holdout", false}, {"p1", "p3", "pythia-far", "holdout", false}, {"smb", "smi", "smol-fit", "fit", true}, {"smb", "smi", "smol-tuned", "holdout", false}}
	for _, g := range groups {
		l, e := l46Read(dir, g.a)
		if e != nil {
			t.Fatal(e)
		}
		r, e := l46Read(dir, g.b)
		if e != nil {
			t.Fatal(e)
		}
		var keys []string
		for k := range l {
			if strings.HasSuffix(k, "#"+g.cohort) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			x, y := l[k], r[k]
			if x.File == "" || y.File == "" || x.Dtype != y.Dtype || x.N != y.N || x.Rows != y.Rows || x.Cols != y.Cols {
				t.Logf("skip incompatible %s %s", g.name, k)
				continue
			}
			dt := map[string]ncNumcoreDType{"F32": ncNumcoreDF32, "BF16": ncNumcoreDBF16, "F16": ncNumcoreDF16}[x.Dtype]
			if !dt.IsFloat() {
				t.Fatal("non-float model")
			}
			read := func(x l46Slice) []byte {
				dat, e := os.ReadFile(filepath.Join(dir, x.File))
				if e != nil || len(dat) != x.N || fmt.Sprintf("%x", sha256.Sum256(dat)) != x.Sha256 {
					t.Fatalf("slice provenance %s, %v", x.File, e)
				}
				return dat
			}
			cls := "attn"
			if strings.Contains(k, "embed") {
				cls = "embedding"
			} else if strings.Contains(k, "mlp") {
				cls = "mlp"
			}
			obj := l46Pair{left: read(x), right: read(y), tech: g.name, group: cls, dt: x.Dtype, name: k, d: dt}
			if g.fit {
				fit = append(fit, obj)
			} else {
				held = append(held, obj)
			}
		}
	}
	return
}

var l46Configs = []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}}

type l46Bank struct {
	c      ncNumcore_nrcCfg
	cnt    [][ncNumcoreNRCSyms]uint32
	tabs   []*ncNumcore_ransTab
	flat   [][ncNumcore_ransM]uint32
	header []byte
}

func l46Train(fit []l46Pair, width int, grouped bool) map[string][]*l46Bank {
	bank := map[string][]*l46Bank{}
	for _, p := range fit {
		key := p.dt
		if grouped {
			key += "/" + p.group
		}
		if bank[key] == nil {
			for _, c := range l46Configs {
				b := &l46Bank{c: c, cnt: make([][ncNumcoreNRCSyms]uint32, c.nc)}
				bank[key] = append(bank[key], b)
			}
		}
		for off := 0; off < len(p.left); off += width {
			end := min(len(p.left), off+width)
			pred := p.left[off:end]
			res := ncNumcoreMakeResidual(ncNumcoreRKey, p.d.Width(), p.right[off:end], pred)
			ex, _ := ncNumcoreExps(p.d, pred)
			for _, b := range bank[key] {
				for i, e := range ex {
					sz := ncNumcoreBitlen(ncNumcoreLE(res, p.d.Width(), i))
					b.cnt[ncNumcore_nrcCtx(b.c, e)][ncNumcore_nrcSym(b.c, sz, e)]++
				}
			}
		}
	}
	for _, banks := range bank {
		for _, b := range banks {
			b.flat = make([][ncNumcore_ransM]uint32, b.c.nc)
			for i, c := range b.cnt {
				if os.Getenv("LR46_SPARSE") != "1" {
					for j := range c {
						c[j]++
					}
				} else {
					any := false
					for _, z := range c {
						any = any || z != 0
					}
					if !any {
						c[0] = 1
					}
				}
				f := ncNumcore_normFreqs(c[:])
				b.header = ncNumcore_appendFreqs(b.header, f)
				t, e := ncNumcore_newTab(f)
				if e != nil {
					panic(e)
				}
				b.tabs = append(b.tabs, t)
				for slot, sy := range t.dec {
					b.flat[i][slot] = uint32(t.freq[sy])<<19 | (uint32(slot)-uint32(t.start[sy]))<<7 | uint32(sy)
				}
			}
		}
	}
	return bank
}
func (b *l46Bank) encode(d ncNumcoreDType, base, res []byte) (int, []byte) {
	w := d.Width()
	ex, eb := ncNumcoreExps(d, base)
	raw := make([]byte, 0, len(res))
	for i, e := range ex {
		sy := ncNumcore_nrcSym(b.c, ncNumcoreBitlen(ncNumcoreLE(res, w, i)), e)
		if b.tabs[ncNumcore_nrcCtx(b.c, e)].freq[sy] == 0 {
			return eb, nil
		}
	}
	var acc uint64
	var bits uint
	for j := range ex {
		x := ncNumcoreLE(res, w, j)
		l := ncNumcoreBitlen(x)
		if l <= 1 {
			continue
		}
		k := uint(l - 1)
		acc |= uint64(x&((1<<k)-1)) << bits
		bits += k
		for bits >= 8 {
			raw = append(raw, byte(acc))
			acc >>= 8
			bits -= 8
		}
	}
	if bits > 0 {
		raw = append(raw, byte(acc))
	}
	enc := ncNumcore_newRansEnc()
	for i := len(ex) - 1; i >= 0; i-- {
		x := ncNumcoreLE(res, w, i)
		e := ex[i]
		sy := ncNumcore_nrcSym(b.c, ncNumcoreBitlen(x), e)
		q := b.tabs[ncNumcore_nrcCtx(b.c, e)]
		enc.put(i&1, uint32(q.freq[sy]), uint32(q.start[sy]))
	}
	out := binary.AppendUvarint(nil, uint64(len(raw)))
	out = append(out, enc.finish()...)
	out = append(out, raw...)
	return eb, out
}

type l46Row struct {
	Cohort, Name, Dtype                                                                                                           string
	Width, Windows, Total, Direct, StockNRC, EngineOracle, SharedOnly, HybridGroup, HybridGlobal, SharedWinGroup, SharedWinGlobal int
}

func l46Log(t testing.TB, x any) { b, _ := json.Marshal(x); t.Log(string(b)) }
func l46Check(t testing.TB, b *l46Bank, dt ncNumcoreDType, eb int, stream, res, pred, target []byte) {
	t.Helper()
	n := len(pred) / dt.Width()
	got, e := l46NRCDecodeFlat(dt, stream, pred, n, b.c, eb, b.flat)
	if e != nil || !bytes.Equal(got, res) {
		t.Fatalf("prepared exact stream: %v", e)
	}
	header := append([]byte{b.c.byte(), byte(eb)}, b.header...)
	ordinary, e := ncNumcoreNRCDecode(dt, append(header, stream...), pred, n)
	if e != nil || !bytes.Equal(ordinary, got) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, dt.Width(), got, pred), target) {
		t.Fatalf("ordinary exact stream: %v", e)
	}
}
func l46Filter(src map[string][]*l46Bank, dt string) map[string][]*l46Bank {
	out := map[string][]*l46Bank{}
	for k, v := range src {
		if strings.HasPrefix(k, dt) {
			out[k] = v
		}
	}
	return out
}

func TestLR46NativeBank(t *testing.T) {
	fit, held := l46Pairs(t, os.Getenv("LR46_CORPUS"))
	// Authentic sections in separate cohorts; shuffled bases and incompressible
	// targets are characterization rather than training input.
	if len(fit) < 3 || len(held) < 3 {
		t.Fatal("insufficient authentic pairs")
	}
	check := held[0]
	var neg1, neg2 l46Pair
	neg1 = check
	neg1.tech = "shuffled-base"
	neg1.left = append(bytes.Clone(neg1.left[4*neg1.d.Width():]), neg1.left[:4*neg1.d.Width()]...)
	neg2 = check
	neg2.tech = "random-target"
	neg2.right = bytes.Clone(neg2.right)
	rng := rand.New(rand.NewPCG(46, 8901))
	for i := range neg2.right {
		neg2.right[i] = byte(rng.Uint32())
	}
	held = append(held, neg1, neg2)
	for _, width := range []int{4096, 16384, 65536} {
		global, grouped := l46Train(fit, width, false), l46Train(fit, width, true)
		build := func(b map[string][]*l46Bank) int {
			out := binary.AppendUvarint([]byte{1, 1}, uint64(len(b)))
			for key, models := range b {
				out = binary.AppendUvarint(out, uint64(len(key)))
				out = append(out, key...)
				out = binary.AppendUvarint(out, uint64(len(models)))
				for _, model := range models {
					out = append(out, model.c.byte())
					out = binary.AppendUvarint(out, uint64(len(model.header)))
					out = append(out, model.header...)
				}
			}
			return len(out) + 32
		}
		l46Log(t, map[string]any{"type": "bank", "window_B": width, "global_bank_B": build(global), "group_bank_B": build(grouped), "global_F16_B": build(l46Filter(global, "F16")), "global_BF16_B": build(l46Filter(global, "BF16")), "group_F16_B": build(l46Filter(grouped, "F16")), "group_BF16_B": build(l46Filter(grouped, "BF16"))})
		for _, p := range held {
			a := l46Row{Cohort: p.tech, Name: p.name, Dtype: p.dt, Width: width, Total: len(p.right)}
			for off := 0; off < len(p.left); off += width {
				end := min(len(p.left), off+width)
				pred, target := p.left[off:end], p.right[off:end]
				w := p.d.Width()
				res := ncNumcoreMakeResidual(ncNumcoreRKey, w, target, pred)
				a.Windows++
				// Common per-window check: 128-bit content digest and payload extent.
				const proof = 20
				direct := min(len(target), len(ncNumcore_deflateBytes(target)))
				if f, ok := ncNumcoreFPEEncode(p.d, target); ok {
					direct = min(direct, len(f))
				}
				local := len(ncNumcoreNRCEncode(p.d, res, pred))
				ex, eb := ncNumcoreExps(p.d, pred)
				optimum := min(direct, local)
				for _, m := range []ncNumcoreResidual{ncNumcoreRKey, ncNumcoreRXor, ncNumcoreRSub} {
					r := ncNumcoreMakeResidual(m, w, target, pred)
					for _, c := range l46Configs {
						optimum = min(optimum, len(ncNumcore_nrcEncodeCfg(c, w, r, ex, eb, len(ex))))
					}
				}
				a.Direct += direct + proof
				a.StockNRC += local + proof
				a.EngineOracle += optimum + proof
				best := func(bs []*l46Bank) (int, int, *l46Bank, []byte) {
					n, epoch, index := int(^uint(0)>>1), 0, -1
					var payload []byte
					for j, x := range bs {
						e, pay := x.encode(p.d, pred, res)
						if pay == nil {
							continue
						}
						if x := len(pay) + 2; x < n {
							n, epoch, index, payload = x, e, j, pay
						}
					}
					if index < 0 {
						return optimum, 0, nil, nil
					}
					return n, epoch, bs[index], payload
				}
				cg, eg, bg, pg := best(global[p.dt])
				ct, et, bt, pt := best(grouped[p.dt+"/"+p.group])
				if bg != nil {
					l46Check(t, bg, p.d, eg, pg, res, pred, target)
				}
				if bt != nil {
					l46Check(t, bt, p.d, et, pt, res, pred, target)
				}
				a.SharedOnly += cg + proof
				// Hybrid uses one escape/format byte per window above the existing frame descriptor.
				a.HybridGlobal += min(cg, optimum) + proof + 1
				a.HybridGroup += min(ct, optimum) + proof + 1
				if cg+1 < optimum {
					a.SharedWinGlobal++
				}
				if ct+1 < optimum {
					a.SharedWinGroup++
				}
			}
			l46Log(t, a)
		}
	}
}
