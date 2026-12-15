//go:build df102lab

package main

// DF102 lab harness: encoder frontier on real pack-record contents.
// Build with -tags df102lab; every test is env-gated.

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// df102Load returns the plaintext of every raw/deflate record of the packs
// under root (the encoder's input when root is a sealed raw store).
func df102Load(t testing.TB, root string) [][]byte {
	var out [][]byte
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".pack" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var preset []byte
		type ent struct {
			codec byte
			p     []byte
			n     int
		}
		var es []ent
		_, err = scanPackLayout(bytes.NewReader(raw), int64(len(raw)), nil, nil, func(_ uint64, e *packEntry) error {
			p := raw[e.off : e.off+uint64(e.stored)]
			if e.codec == packCodecPresetDict {
				preset = p
				return nil
			}
			es = append(es, ent{e.codec, p, int(e.logical)})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			switch e.codec {
			case packCodecRaw:
				out = append(out, e.p)
			case packCodecDeflate, packCodecPreset:
				d := make([]byte, e.n)
				var dict []byte
				if e.codec == packCodecPreset {
					dict = preset
				}
				if err := inflateExact(d, e.p, dict); err != nil {
					t.Fatal(err)
				}
				out = append(out, d)
			}
		}
		return nil
	})
	return out
}

func df102Stores(t testing.TB) [][2]string {
	v := os.Getenv("ZEROS3_DF102_STORES")
	if v == "" {
		t.Skip("set ZEROS3_DF102_STORES=name=dir,...")
	}
	var out [][2]string
	for _, kv := range strings.Split(v, ",") {
		n, d, _ := strings.Cut(kv, "=")
		out = append(out, [2]string{n, d})
	}
	return out
}

// TestDF102Census: record count and bytes by logical size class.
func TestDF102Census(t *testing.T) {
	bounds := []int{1 << 10, 4 << 10, 16 << 10, 64 << 10, 256 << 10, 1 << 20, 4 << 20, 1 << 40}
	for _, st := range df102Stores(t) {
		recs := df102Load(t, st[1])
		cnt := make([]int, len(bounds))
		by := make([]int64, len(bounds))
		var tot int64
		mx := 0
		for _, r := range recs {
			i := sort.SearchInts(bounds, len(r))
			cnt[i]++
			by[i] += int64(len(r))
			tot += int64(len(r))
			mx = max(mx, len(r))
		}
		var b strings.Builder
		for i := range bounds {
			fmt.Fprintf(&b, " <=%dK:%d/%.1f%%", bounds[i]>>10, cnt[i], 100*float64(by[i])/float64(tot))
		}
		t.Logf("%s recs=%d bytes=%d max=%d%s", st[0], len(recs), tot, mx, b.String())
	}
}

var _ = io.Discard
var _ = flate.BestSpeed
var _ = math.Inf
var _ = slices.Sort[[]int]
var _ = time.Now

// df102Big returns records in (lo, hi] bytes of every store.
func df102Sel(t testing.TB, dir string, lo, hi int) ([][]byte, int) {
	var out [][]byte
	tot := 0
	for _, r := range df102Load(t, dir) {
		if len(r) > lo && len(r) <= hi {
			out = append(out, r)
			tot += len(r)
		}
	}
	return out, tot
}

type df102Coder struct {
	name string
	enc  func(d []byte) ([]byte, bool) // stored payload (ok false: raw)
}

func df102Coders(t testing.TB) []df102Coder {
	var cs []df102Coder
	w6, _ := flate.NewWriter(nil, 6)
	_ = w6

	flateC := func(lvl int) df102Coder {
		w, _ := flate.NewWriter(nil, lvl)
		if lvl == 6 {
			w = w6
		}
		var cb packCompressorBuf
		return df102Coder{fmt.Sprintf("flate%d", lvl), func(d []byte) ([]byte, bool) {
			cb.b, cb.limit = cb.b[:0], len(d)-max(1, len(d)/16)
			w.Reset(&cb)
			if _, err := w.Write(d); err != nil {
				return nil, false
			}
			if err := w.Close(); err != nil {
				return nil, false
			}
			return cb.b, true
		}}
	}
	for _, a := range strings.Split(cmp72(os.Getenv("ZEROS3_DF102_ARMS"), "flate6,pd,bd"), ";") {
		switch {
		case strings.HasPrefix(a, "flate"):
			var l int
			fmt.Sscanf(a, "flate%d", &l)
			cs = append(cs, flateC(l))
		case strings.HasPrefix(a, "pd"):
			var pd pdEncoder
			if a != "pd" {
				fmt.Sscanf(a, "pd%d,%d,%d,%d", &pd.P.chain, &pd.P.dictChain, &pd.P.nice, &pd.P.lazy)
			}
			var dst []byte
			cs = append(cs, df102Coder{a, func(d []byte) ([]byte, bool) {
				var ok bool
				dst, ok = pd.Encode(dst[:0], nil, d, len(d)-max(1, len(d)/16))
				return dst, ok
			}})
		case strings.HasPrefix(a, "bd"):
			e := &bdEncoder{P: bdDefault}
			name := a
			if strings.HasPrefix(a, "bdm") {
				e.P.mask = true
				a = "bd" + a[3:]
			}
			if a != "bd" {
				var lg int
				fmt.Sscanf(a, "bd%d,%d,%d,%d,%d,%d,%d,%d,%d,%d", &e.P.ways, &e.P.lazy, &e.P.nice, &e.P.skip, &lg, &e.P.blockToks, &e.P.insertMax, &e.P.tooFar, &e.P.good, &e.P.stride)
				e.P.long = lg != 0
			}
			var dst []byte
			cs = append(cs, df102Coder{name, func(d []byte) ([]byte, bool) {
				var ok bool
				dst, ok = e.Encode(dst[:0], d, len(d)-max(1, len(d)/16))
				return dst, ok
			}})
		}
	}
	return cs
}

// TestDF102Enc: stored bytes, encode and decode ns per logical byte of each
// arm (ZEROS3_DF102_ARMS, ';'-separated) over the records of each store in
// (ZEROS3_DF102_LO, ZEROS3_DF102_HI]. Arms interleave per round; min of rounds.
// Every output is decoded and compared.
func TestDF102Enc(t *testing.T) {
	lo, hi := df19EnvInt("ZEROS3_DF102_LO", 4<<10), df19EnvInt("ZEROS3_DF102_HI", 1<<30)
	rounds := df19EnvInt("ZEROS3_DF102_ROUNDS", 3)
	for _, st := range df102Stores(t) {
		datas, total := df102Sel(t, st[1], lo, hi)
		if len(datas) == 0 {
			continue
		}
		cs := df102Coders(t)
		best := make([]float64, len(cs))
		dbest := make([]float64, len(cs))
		size := make([]int, len(cs))
		for i := range best {
			best[i], dbest[i] = math.Inf(1), math.Inf(1)
		}
		dbuf := make([]byte, 1<<20)
		outs := make([][]byte, len(datas))
		for r := 0; r < rounds; r++ {
			for i, c := range cs {
				size[i] = 0
				t0 := time.Now()
				for k, d := range datas {
					o, ok := c.enc(d)
					if !ok || len(o) >= len(d) {
						size[i] += len(d)
						outs[k] = nil
					} else {
						size[i] += len(o)
						if r == 0 || outs[k] == nil {
							outs[k] = append(outs[k][:0], o...)
						} else {
							outs[k] = append(outs[k][:0], o...)
						}
					}
				}
				best[i] = min(best[i], time.Since(t0).Seconds())
				t0 = time.Now()
				for k, o := range outs {
					if o == nil {
						continue
					}
					if err := inflateExact(dbuf[:len(datas[k])], o, nil); err != nil || !bytes.Equal(dbuf[:len(datas[k])], datas[k]) {
						t.Fatalf("%s %s record %d: decode mismatch %v", st[0], c.name, k, err)
					}
				}
				dbest[i] = min(dbest[i], time.Since(t0).Seconds())
			}
		}
		for i, c := range cs {
			t.Logf(`{"store":%q,"arm":%q,"recs":%d,"logical":%d,"stored":%d,"ratio":%.4f,"enc_ns_b":%.2f,"dec_ns_b":%.3f}`, st[0], c.name, len(datas), total, size[i],
				float64(size[i])/float64(total), best[i]*1e9/float64(total), dbest[i]*1e9/float64(total))
		}
	}
}

type df102Small struct {
	data, dict []byte
	ctx        *pdContext
}

// df102LoadSmall returns every record <= packPresetMaxRecord of the packs under
// root with the preset context it was coded with (codec 4) or none.
func df102LoadSmall(t testing.TB, root string) []df102Small {
	var out []df102Small
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".pack" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var preset []byte
		var ctx *pdContext
		type ent struct {
			codec byte
			p     []byte
			n     int
		}
		var es []ent
		scanPackLayout(bytes.NewReader(raw), int64(len(raw)), nil, nil, func(_ uint64, e *packEntry) error {
			p := raw[e.off : e.off+uint64(e.stored)]
			if e.codec == packCodecPresetDict {
				preset = p
				ctx = newPDContext(p)
				return nil
			}
			es = append(es, ent{e.codec, p, int(e.logical)})
			return nil
		})
		for _, e := range es {
			if e.n > packPresetMaxRecord || (e.codec != packCodecDeflate && e.codec != packCodecPreset) {
				continue
			}
			s := df102Small{data: make([]byte, e.n)}
			if e.codec == packCodecPreset {
				s.dict, s.ctx = preset, ctx
			}
			if err := inflateExact(s.data, e.p, s.dict); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		return nil
	})
	return out
}

// TestDF102BlockChoice (D74-F): for every compressed small record of each
// store, the stored length with the fixed and the dynamic code, the incumbent
// choice, and the engine inflater's time to decode each coding (min of rounds).
// Reports the distribution of the dynamic code's byte saving and the per-record
// decode-time difference.
func TestDF102BlockChoice(t *testing.T) {
	rounds := df19EnvInt("ZEROS3_DF102_ROUNDS", 7)
	for _, st := range df102Stores(t) {
		recs := df102LoadSmall(t, st[1])
		if len(recs) == 0 {
			continue
		}
		var e pdEncoder
		code := func(bias int) [][]byte {
			e.fixedBias = bias
			outs := make([][]byte, len(recs))
			for i, r := range recs {
				o, ok := e.Encode(nil, r.ctx, r.data, len(r.data)-max(1, len(r.data)/16))
				if ok {
					outs[i] = o
				}
			}
			return outs
		}
		fix, dyn, cur := code(1<<30), code(-1<<30), code(0)
		dec := func(outs [][]byte, sel []int) float64 {
			best := math.Inf(1)
			buf := make([]byte, packPresetMaxRecord)
			for range rounds {
				t0 := time.Now()
				for _, i := range sel {
					if err := inflateExact(buf[:len(recs[i].data)], outs[i], recs[i].dict); err != nil {
						t.Fatal(err)
					}
				}
				best = min(best, time.Since(t0).Seconds())
			}
			return best
		}
		// Records the incumbent codes dynamically, by byte saving of dynamic over fixed.
		var sel []int
		hist := map[int]int{}
		var logical, curBytes int
		for i := range recs {
			if cur[i] == nil {
				continue
			}
			logical += len(recs[i].data)
			curBytes += len(cur[i])
			if fix[i] == nil || dyn[i] == nil || cur[i][0]>>1&3 != 2 {
				continue
			}
			sel = append(sel, i)
			d := len(fix[i]) - len(dyn[i])
			if d < 4 {
				hist[d-4]++ // -4..-1: exact savings 0..3
			} else {
				hist[min(d, 64)/4*4]++
			}
		}
		var all []int
		for i := range recs {
			if fix[i] != nil && dyn[i] != nil {
				all = append(all, i)
			}
		}
		tf, td := dec(fix, sel), dec(dyn, sel)
		keys := slices.Sorted(func(y func(int) bool) {
			for k := range hist {
				if !y(k) {
					return
				}
			}
		})
		var hb strings.Builder
		for _, k := range keys {
			fmt.Fprintf(&hb, " %d:%d", k, hist[k])
		}
		var presetN int
		for _, i := range sel {
			if recs[i].ctx != nil {
				presetN++
			}
		}
		t.Logf(`{"store":%q,"small":%d,"coded":%d,"logical":%d,"cur_bytes":%d,"dyn_chosen":%d,"dyn_preset":%d,"dec_fix_us":%.3f,"dec_dyn_us":%.3f,"dyn_minus_fix_us":%.3f}`,
			st[0], len(recs), len(all), logical, curBytes, len(sel), presetN, tf*1e6/float64(max(1, len(sel))), td*1e6/float64(max(1, len(sel))), (td-tf)*1e6/float64(max(1, len(sel))))
		t.Logf("%s saving(dyn vs fixed, bytes, 4-byte bins; 64 = >=64):%s", st[0], hb.String())
	}
}
