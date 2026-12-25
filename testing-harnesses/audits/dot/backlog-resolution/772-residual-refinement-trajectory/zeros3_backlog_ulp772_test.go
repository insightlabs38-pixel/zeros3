package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"testing"
	"time"
)

type cfg772 struct {
	contexts int
	shift    bool
}

func ctx772(er uint8, n int) int { return int(er) >> (6 - bits.TrailingZeros(uint(n))) }
func sym772(r uint32, er uint8, shift bool) (sym int, tail uint) {
	s := bits.Len32(r)
	top := min(max(s-1, 0), 2)
	tail = uint(max(s-1-top, 0))
	pre := int(r>>tail) & ((1 << top) - 1)
	l := s
	if shift {
		l += int(er)
	}
	return l*4 + pre, tail
}
func encode772(d ncNumcoreDType, res, pred []byte, c cfg772) []byte {
	w := d.Width()
	n := len(res) / w
	er, eb := ncNumcoreExps(d, pred)
	alphabet := 4 * (8*w + 65)
	cnt := make([][]uint32, c.contexts)
	for i := range cnt {
		cnt[i] = make([]uint32, alphabet)
	}
	syms := make([]uint16, n)
	ctxs := make([]uint8, n)
	var raw []byte
	var acc uint64
	var have uint
	rawBits := 0
	for i := 0; i < n; i++ {
		r := ncNumcoreLE(res, w, i)
		s, t := sym772(r, er[i], c.shift)
		x := ctx772(er[i], c.contexts)
		syms[i] = uint16(s)
		ctxs[i] = uint8(x)
		cnt[x][s]++
		if t > 0 {
			rawBits += int(t)
			acc |= (uint64(r) & ((1 << t) - 1)) << have
			have += t
			for have >= 8 {
				raw = append(raw, byte(acc))
				acc >>= 8
				have -= 8
			}
		}
	}
	if have > 0 {
		raw = append(raw, byte(acc))
	}
	shift := byte(0)
	if c.shift {
		shift = 1
	}
	out := []byte{byte(c.contexts), shift, byte(eb)}
	tabs := make([]*ncNumcore_ransTab, c.contexts)
	for j := range cnt {
		f := ncNumcore_normFreqs(cnt[j])
		out = ncNumcore_appendFreqs(out, f)
		tabs[j], _ = ncNumcore_newTab(f)
	}
	out = binary.AppendUvarint(out, uint64(rawBits))
	enc := ncNumcore_newRansEnc()
	for i := n - 1; i >= 0; i-- {
		t := tabs[ctxs[i]]
		j := syms[i]
		enc.put(i&1, uint32(t.freq[j]), uint32(t.start[j]))
	}
	out = append(out, enc.finish()...)
	return append(out, raw...)
}
func decode772(d ncNumcoreDType, b, pred []byte) ([]byte, error) {
	w := d.Width()
	n := len(pred) / w
	if len(b) < 3 {
		return nil, fmt.Errorf("ref header")
	}
	c := cfg772{int(b[0]), b[1] == 1}
	if c.contexts != 1 && c.contexts != 4 && c.contexts != 8 || b[1] > 1 {
		return nil, fmt.Errorf("ref config")
	}
	er, eb := ncNumcoreExps(d, pred)
	if int(b[2]) != eb {
		return nil, fmt.Errorf("ref exponent")
	}
	pos := 3
	alphabet := 4 * (8*w + 65)
	tabs := make([]*ncNumcore_ransTab, c.contexts)
	for j := range tabs {
		f, k, e := ncNumcore_readFreqs(b[pos:], alphabet)
		if e != nil {
			return nil, e
		}
		pos += k
		tabs[j], e = ncNumcore_newTab(f)
		if e != nil {
			return nil, e
		}
	}
	rawBits, k := binary.Uvarint(b[pos:])
	if k <= 0 || rawBits > uint64(n*8*w) {
		return nil, fmt.Errorf("ref raw length")
	}
	pos += k
	dec, k, e := ncNumcore_newRansDec(b[pos:])
	if e != nil {
		return nil, e
	}
	pos += k
	if uint64(len(b)-pos) != (rawBits+7)/8 {
		return nil, fmt.Errorf("ref raw bytes")
	}
	raw := b[pos:]
	var bp uint64
	out := make([]byte, n*w)
	for i := 0; i < n; i++ {
		tab := tabs[ctx772(er[i], c.contexts)]
		sym, e := dec.get(i&1, tab)
		if e != nil {
			return nil, e
		}
		s, pre := sym/4, sym%4
		if c.shift {
			s -= int(er[i])
		}
		if s < 0 || s > 8*w {
			return nil, fmt.Errorf("ref symbol")
		}
		top := min(max(s-1, 0), 2)
		tail := max(s-1-top, 0)
		if pre >= 1<<top || bp+uint64(tail) > rawBits {
			return nil, fmt.Errorf("ref refinement bounds")
		}
		var value uint32
		if s > 0 {
			value = uint32(1)<<(s-1) | uint32(pre)<<tail
		}
		if tail > 0 {
			at := int(bp >> 3)
			var word uint64
			if at+8 <= len(raw) {
				word = binary.LittleEndian.Uint64(raw[at:])
			} else {
				for j := 0; j < 8 && at+j < len(raw); j++ {
					word |= uint64(raw[at+j]) << uint(8*j)
				}
			}
			value |= uint32(word>>uint(bp&7)) & ((uint32(1) << uint(tail)) - 1)
			bp += uint64(tail)
		}
		ncNumcorePutLE(out, w, i, value)
	}
	if bp != rawBits {
		return nil, fmt.Errorf("ref raw consumption")
	}
	if rawBits%8 != 0 && raw[len(raw)-1]>>(rawBits%8) != 0 {
		return nil, fmt.Errorf("ref padding")
	}
	for j := 0; j < 2; j++ {
		if dec.pos[j] != len(dec.buf[j]) || dec.x[j] != ncNumcore_ransL {
			return nil, fmt.Errorf("ref rans consumption")
		}
	}
	return out, nil
}

type stats772 struct {
	windows, wins                        int
	orig, native, key, ref, oracle       int64
	nativeEnc, nativeDec, refEnc, refDec time.Duration
}

func panel772(t *testing.T, d ncNumcoreDType, a, b []byte, label string) (st stats772) {
	t.Helper()
	w := d.Width()
	const elems = 1 << 16
	for at := 0; at < len(a); at += elems * w {
		n := min(elems*w, len(a)-at)
		pred, target := a[at:at+n], b[at:at+n]
		st.windows++
		st.orig += int64(n)
		var baseline int
		var keyRes []byte
		for _, mode := range []ncNumcoreResidual{ncNumcoreRKey, ncNumcoreRXor, ncNumcoreRSub} {
			res := ncNumcoreMakeResidual(mode, w, target, pred)
			now := time.Now()
			p := ncNumcoreNRCEncode(d, res, pred)
			en := time.Since(now)
			now = time.Now()
			v, e := ncNumcoreNRCDecode(d, p, pred, n/w)
			de := time.Since(now)
			if e != nil || !bytes.Equal(v, res) || !bytes.Equal(ncNumcoreApplyResidual(mode, w, v, pred), target) {
				t.Fatal("native residual", label, mode, e)
			}
			if baseline == 0 || len(p) < baseline {
				baseline = len(p)
			}
			if mode == ncNumcoreRKey {
				keyRes = res
				st.key += int64(len(p))
				st.nativeEnc += en
				st.nativeDec += de
			}
		}
		st.native += int64(baseline)
		best := 0
		fixed := 0
		for _, c := range []cfg772{{1, false}, {4, false}, {4, true}, {8, false}, {8, true}} {
			now := time.Now()
			p := encode772(d, keyRes, pred, c)
			en := time.Since(now)
			now = time.Now()
			v, e := decode772(d, p, pred)
			de := time.Since(now)
			if e != nil || !bytes.Equal(v, keyRes) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, w, v, pred), target) {
				t.Fatal("exact joint residual", label, c, e)
			}
			if best == 0 || len(p) < best {
				best = len(p)
			}
			if c == (cfg772{4, true}) {
				fixed = len(p)
				st.refEnc += en
				st.refDec += de
			}
		}
		st.ref += int64(fixed)
		st.oracle += int64(best)
		if best < baseline {
			st.wins++
		}
	}
	return
}
func add772(a *stats772, b stats772) {
	a.windows += b.windows
	a.wins += b.wins
	a.orig += b.orig
	a.native += b.native
	a.key += b.key
	a.ref += b.ref
	a.oracle += b.oracle
	a.nativeEnc += b.nativeEnc
	a.nativeDec += b.nativeDec
	a.refEnc += b.refEnc
	a.refDec += b.refDec
}
func TestBacklogULP772(t *testing.T) {
	// Exact bit-pattern edge controls, not compression-performance corpus.
	for _, d := range []ncNumcoreDType{ncNumcoreDBF16, ncNumcoreDF16, ncNumcoreDF32} {
		w := d.Width()
		patterns := []uint32{0, 1, 0x8000, 0x7f80, 0xff80, 0x7fc1, 0x0001, 0x7f7f, 0x7c00, 0xfc00, 0x7e01, 0xffff}
		if w == 4 {
			patterns = []uint32{0, 1, 0x80000000, 0x7f800000, 0xff800000, 0x7fc12345, 0x7f7fffff, 0xffffffff}
		}
		a, b := make([]byte, 1024*w), make([]byte, 1024*w)
		for i := 0; i < 1024; i++ {
			ncNumcorePutLE(a, w, i, patterns[i%len(patterns)])
			ncNumcorePutLE(b, w, i, patterns[(i*3+1)%len(patterns)])
		}
		_ = panel772(t, d, a, b, "exact-edge-control")
	}
	root := os.Getenv("ZEROS3_BACKLOG_772_ROOT")
	_ = root
	pairs := []struct{ name, a, b string }{
		{"qwen-general", "/tmp/zs-qwen572/base-subset.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"},
		{"qwen-coder", "/tmp/zs-coder584/coder-base-subset.safetensors", "/tmp/zs-coder584/coder-instruct-subset.safetensors"},
		{"smol", "/tmp/zs289-corpus/base-subset.safetensors", "/tmp/zs289-corpus/instruct-subset.safetensors"},
		{"pythia-early", "/tmp/zs-pythia772/early-a-subset.safetensors", "/tmp/zs-pythia772/early-b-subset.safetensors"},
		{"pythia-late", "/tmp/zs-pythia772/late-a-subset.safetensors", "/tmp/zs-pythia772/late-b-subset.safetensors"},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			a, e := os.ReadFile(p.a)
			if os.IsNotExist(e) && len(p.name) >= 6 && p.name[:6] == "pythia" {
				t.Skip("actual trajectory subset unavailable")
			}
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(p.b)
			if os.IsNotExist(e) && len(p.name) >= 6 && p.name[:6] == "pythia" {
				t.Skip("actual trajectory subset unavailable")
			}
			if e != nil {
				t.Fatal(e)
			}
			fa, e := repSTParse(bytes.NewReader(a), int64(len(a)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			fb, e := repSTParse(bytes.NewReader(b), int64(len(b)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			am := map[string]repSTTensor{}
			for _, x := range fa.Tensors {
				am[x.Name] = x
			}
			totals := map[string]*stats772{"original": {}, "exact-narrow": {}}
			for _, x := range fb.Tensors {
				y, ok := am[x.Name]
				if !ok || x.DType != y.DType || x.Size() != y.Size() || fmt.Sprint(x.Shape) != fmt.Sprint(y.Shape) {
					t.Fatal("unaligned actual tensor", x.Name)
				}
				var dt ncNumcoreDType
				switch x.DType {
				case "BF16":
					dt = ncNumcoreDBF16
				case "F16":
					dt = ncNumcoreDF16
				case "F32":
					dt = ncNumcoreDF32
				default:
					continue
				}
				aa, bb := a[fa.DataStart+y.Begin:fa.DataStart+y.End], b[fb.DataStart+x.Begin:fb.DataStart+x.End]
				st := panel772(t, dt, aa, bb, p.name+"/"+x.Name)
				add772(totals["original"], st)
				t.Logf("tensor772 family=%s tensor=%s dtype=%s windows=%d original=%d native_best=%d native_key=%d joint_fixed=%d joint_oracle=%d wins=%d", p.name, x.Name, x.DType, st.windows, st.orig, st.native, st.key, st.ref, st.oracle, st.wins)
				if dt == ncNumcoreDF32 {
					for _, d := range []ncNumcoreDType{ncNumcoreDBF16, ncNumcoreDF16} {
						na, oka := ncNumcoreNarrow(aa, d)
						nb, okb := ncNumcoreNarrow(bb, d)
						if oka && okb && bytes.Equal(ncNumcoreWiden(na, d), aa) && bytes.Equal(ncNumcoreWiden(nb, d), bb) {
							st := panel772(t, d, na, nb, p.name+"/exact-narrow/"+x.Name)
							add772(totals["exact-narrow"], st)
							break
						}
					}
				}
			}
			for _, lane := range []string{"original", "exact-narrow"} {
				st := totals[lane]
				if st.windows == 0 {
					continue
				}
				t.Logf("ulp772 family=%s lane=%s windows=%d original=%d native_best=%d native_key=%d joint_fixed=%d joint_oracle=%d wins=%d native_key_enc=%s native_key_dec=%s joint_fixed_enc=%s joint_fixed_dec=%s", p.name, lane, st.windows, st.orig, st.native, st.key, st.ref, st.oracle, st.wins, st.nativeEnc, st.nativeDec, st.refEnc, st.refDec)
			}
		})
	}
}
