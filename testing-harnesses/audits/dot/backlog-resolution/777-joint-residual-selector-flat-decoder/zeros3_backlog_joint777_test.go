package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
	"testing"
	"time"
)

// Shared underlying exact counts, no output or prior-window lookahead.
var configs777 = []cfg772{{1, false}, {4, false}, {4, true}, {8, false}, {8, true}}

func choose777(d ncNumcoreDType, res, pred []byte) (cfg772, [5]float64) {
	w := d.Width()
	er, _ := ncNumcoreExps(d, pred)
	al := 4 * (8*w + 65)
	plain, shift := make([]uint32, 8*al), make([]uint32, 8*al)
	for i := range er {
		r := ncNumcoreLE(res, w, i)
		sym, _ := sym772(r, er[i], false)
		ctx := int(er[i] >> 3)
		plain[ctx*al+sym]++
		shift[ctx*al+sym+4*int(er[i])]++
	}
	var scores [5]float64
	for j, c := range configs777 {
		rows := plain
		if c.shift {
			rows = shift
		}
		for k := 0; k < c.contexts; k++ {
			count := make([]uint32, al)
			span := 8 / c.contexts
			for v := k * span; v < (k+1)*span; v++ {
				for x, n := range rows[v*al : (v+1)*al] {
					count[x] += n
				}
			}
			f := ncNumcore_normFreqs(count)
			// Charge exact variable-length serialized table, plus ideal normalized rANS symbol bits.
			score := float64(len(ncNumcore_appendFreqs(nil, f)))
			for i, n := range count {
				if n > 0 {
					score += float64(n) * math.Log2(float64(ncNumcore_ransM)/float64(f[i])) / 8
				}
			}
			scores[j] += score
		}
	}
	k := 0
	for i := 1; i < len(scores); i++ {
		if scores[i] < scores[k] {
			k = i
		}
	}
	return configs777[k], scores
}
func flatDecode777(d ncNumcoreDType, b, pred []byte) ([]byte, error) {
	w := d.Width()
	n := len(pred) / w
	if len(b) < 3 {
		return nil, fmt.Errorf("header")
	}
	c := cfg772{int(b[0]), b[1] == 1}
	if (c.contexts != 1 && c.contexts != 4 && c.contexts != 8) || b[1] > 1 {
		return nil, fmt.Errorf("config")
	}
	er, eb := ncNumcoreExps(d, pred)
	if int(b[2]) != eb {
		return nil, fmt.Errorf("exponent")
	}
	pos := 3
	al := 4 * (8*w + 65)
	flat := make([][ncNumcore_ransM]uint64, c.contexts)
	for k := range flat {
		f, z, e := ncNumcore_readFreqs(b[pos:], al)
		if e != nil {
			return nil, e
		}
		pos += z
		start := 0
		for s, freq := range f {
			for j := 0; j < int(freq); j++ {
				if start+j >= ncNumcore_ransM {
					return nil, fmt.Errorf("table overflow")
				}
				flat[k][start+j] = uint64(freq)<<21 | uint64(j)<<9 | uint64(s)
			}
			start += int(freq)
		}
		if start != 0 && start != ncNumcore_ransM {
			return nil, fmt.Errorf("table sum")
		}
	}
	rawBits, k := binary.Uvarint(b[pos:])
	if k <= 0 || rawBits > uint64(n*8*w) {
		return nil, fmt.Errorf("raw")
	}
	pos += k
	dec, k, e := ncNumcore_newRansDec(b[pos:])
	if e != nil {
		return nil, e
	}
	pos += k
	if uint64(len(b)-pos) != (rawBits+7)/8 {
		return nil, fmt.Errorf("raw size")
	}
	raw := b[pos:]
	out := make([]byte, n*w)
	var bp uint64
	x0, x1 := dec.x[0], dec.x[1]
	b0, b1 := dec.buf[0], dec.buf[1]
	p0, p1 := dec.pos[0], dec.pos[1]
	shift := 6 - bits.TrailingZeros(uint(c.contexts))
	for i, v := range er {
		tab := &flat[int(v)>>shift]
		var entry uint64
		if i&1 == 0 {
			entry = tab[x0&(ncNumcore_ransM-1)]
			x0 = uint32(entry>>21)*(x0>>ncNumcore_ransBits) + uint32(entry>>9)&4095
			for x0 < ncNumcore_ransL {
				if p0 >= len(b0) {
					return nil, fmt.Errorf("lane0")
				}
				x0 = x0<<8 | uint32(b0[p0])
				p0++
			}
		} else {
			entry = tab[x1&(ncNumcore_ransM-1)]
			x1 = uint32(entry>>21)*(x1>>ncNumcore_ransBits) + uint32(entry>>9)&4095
			for x1 < ncNumcore_ransL {
				if p1 >= len(b1) {
					return nil, fmt.Errorf("lane1")
				}
				x1 = x1<<8 | uint32(b1[p1])
				p1++
			}
		}
		sym := int(entry & 511)
		length := sym >> 2
		if c.shift {
			length -= int(v)
		}
		if length < 0 || length > 8*w {
			return nil, fmt.Errorf("length")
		}
		top := min(max(length-1, 0), 2)
		tail := max(length-1-top, 0)
		pre := sym & 3
		if pre >= 1<<top {
			return nil, fmt.Errorf("prefix")
		}
		var value uint32
		if length > 0 {
			value = (uint32(1) << uint(length-1)) | uint32(pre)<<uint(tail)
		}
		if tail > 0 {
			if bp+uint64(tail) > rawBits {
				return nil, fmt.Errorf("tail")
			}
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
	if bp != rawBits || (rawBits%8 != 0 && raw[len(raw)-1]>>(rawBits%8) != 0) || p0 != len(b0) || p1 != len(b1) || x0 != ncNumcore_ransL || x1 != ncNumcore_ransL {
		return nil, fmt.Errorf("terminal")
	}
	return out, nil
}

type stats777 struct {
	n, wins, matched                                    int
	native, chosen, oracle                              int64
	stockEnc, stockDec, choose, refEnc, refDec, flatDec time.Duration
	cfg                                                 [5]int
}

func TestBacklogJoint777(t *testing.T) {
	pairs := [][3]string{{"qwen-general", "/tmp/zs-qwen572/base-subset.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"}, {"qwen-coder", "/tmp/zs-coder584/coder-base-subset.safetensors", "/tmp/zs-coder584/coder-instruct-subset.safetensors"}, {"smol", "/tmp/zs289-corpus/base-subset.safetensors", "/tmp/zs289-corpus/instruct-subset.safetensors"}, {"pythia-early", "/tmp/zs-pythia772/early-a-subset.safetensors", "/tmp/zs-pythia772/early-b-subset.safetensors"}, {"pythia-late", "/tmp/zs-pythia772/late-a-subset.safetensors", "/tmp/zs-pythia772/late-b-subset.safetensors"}}
	for _, p := range pairs {
		t.Run(p[0], func(t *testing.T) {
			a, e := os.ReadFile(p[1])
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(p[2])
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
			var st stats777
			for _, x := range fb.Tensors {
				y, ok := am[x.Name]
				if !ok || y.DType != x.DType || y.Size() != x.Size() || fmt.Sprint(y.Shape) != fmt.Sprint(x.Shape) {
					t.Fatal("unaligned", x.Name)
				}
				var d ncNumcoreDType
				switch x.DType {
				case "BF16":
					d = ncNumcoreDBF16
				case "F16":
					d = ncNumcoreDF16
				case "F32":
					d = ncNumcoreDF32
				default:
					continue
				}
				aa, bb := a[fa.DataStart+y.Begin:fa.DataStart+y.End], b[fb.DataStart+x.Begin:fb.DataStart+x.End]
				w := d.Width()
				for at := 0; at < len(bb); at += 65536 * w {
					end := min(at+65536*w, len(bb))
					pred, tar := aa[at:end], bb[at:end]
					res := ncNumcoreMakeResidual(ncNumcoreRKey, w, tar, pred)
					now := time.Now()
					native := ncNumcoreNRCEncode(d, res, pred)
					st.stockEnc += time.Since(now)
					now = time.Now()
					got, e := ncNumcoreNRCDecode(d, native, pred, len(tar)/w)
					st.stockDec += time.Since(now)
					if e != nil || !bytes.Equal(got, res) {
						t.Fatal("native", e)
					}
					now = time.Now()
					c, _ := choose777(d, res, pred)
					st.choose += time.Since(now)
					now = time.Now()
					v := encode772(d, res, pred, c)
					st.refEnc += time.Since(now)
					now = time.Now()
					got, e = decode772(d, v, pred)
					st.refDec += time.Since(now)
					if e != nil || !bytes.Equal(got, res) {
						t.Fatal("generic", e)
					}
					now = time.Now()
					got, e = flatDecode777(d, v, pred)
					st.flatDec += time.Since(now)
					if e != nil || !bytes.Equal(got, res) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, w, got, pred), tar) {
						t.Fatal("flat", e)
					}
					best := len(v)
					for i, q := range configs777 {
						if q == c {
							st.cfg[i]++
						}
						if q != c {
							best = min(best, len(encode772(d, res, pred, q)))
						}
					}
					st.n++
					st.native += int64(len(native))
					st.chosen += int64(len(v))
					st.oracle += int64(best)
					if len(v) < len(native) {
						st.wins++
					}
					if len(v) == best {
						st.matched++
					}
				}
			}
			t.Logf("joint777 family=%s windows=%d native_key=%d selected=%d oracle=%d wins=%d exact_oracle=%d cfg=%v native_enc=%s native_dec=%s select=%s joint_enc=%s generic_dec=%s flat_dec=%s", p[0], st.n, st.native, st.chosen, st.oracle, st.wins, st.matched, st.cfg, st.stockEnc, st.stockDec, st.choose, st.refEnc, st.refDec, st.flatDec)
		})
	}
}
