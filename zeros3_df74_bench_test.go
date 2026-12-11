package main

// DF74 research harness: the DEFLATE record codec on real pack records.
// Env-gated measurements; nothing here runs in an ordinary test pass.

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type df74Rec struct {
	codec   byte
	stored  []byte
	logical int
	sum     [32]byte
	dict    []byte // preset context (codec 4)
}

// df74Records loads every record of the packs under root; codec 4 records
// carry their pack's preset context.
func df74Records(t testing.TB, root string) []df74Rec {
	var recs []df74Rec
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".pack" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var preset []byte
		var mine []df74Rec
		_, err = scanPackLayout(bytes.NewReader(raw), int64(len(raw)), nil, nil, func(_ uint64, e *packEntry) error {
			p := raw[e.off : e.off+uint64(e.stored)]
			if e.codec == packCodecPresetDict {
				preset = p
			}
			mine = append(mine, df74Rec{codec: e.codec, stored: p, logical: int(e.logical), sum: e.sha})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		for i := range mine {
			if mine[i].codec == packCodecPreset {
				mine[i].dict = preset
			}
		}
		recs = append(recs, mine...)
		return nil
	})
	return recs
}

// df74Stores is ZEROS3_DF74_STORES: name=dir pairs, comma separated.
func df74Stores(t testing.TB) [][2]string {
	v := os.Getenv("ZEROS3_DF74_STORES")
	if v == "" {
		t.Skip("set ZEROS3_DF74_STORES=name=dir,...")
	}
	var out [][2]string
	for _, kv := range strings.Split(v, ",") {
		n, d, _ := strings.Cut(kv, "=")
		out = append(out, [2]string{n, d})
	}
	return out
}

// df74Blocks walks a DEFLATE stream's block headers with the engine's bit
// reader rules (via compress/flate for the parse is not exposed), returning
// the block types; it decodes with inflateExact to know the stream is valid
// and estimates block boundaries only for the first block.
func df74FirstBlock(p []byte) int {
	if len(p) == 0 {
		return -1
	}
	return int(p[0]>>1) & 3
}

// TestDF74Census reports the record classes of each store: codec, logical
// size bucket, first block type and ratio.
func TestDF74Census(t *testing.T) {
	for _, st := range df74Stores(t) {
		recs := df74Records(t, st[1])
		type agg struct{ n, logical, stored int }
		by := map[string]*agg{}
		add := func(k string, r df74Rec) {
			a := by[k]
			if a == nil {
				a = &agg{}
				by[k] = a
			}
			a.n++
			a.logical += r.logical
			a.stored += len(r.stored)
		}
		for _, r := range recs {
			b := "?"
			switch {
			case r.logical <= 4<<10:
				b = "<=4K"
			case r.logical <= 16<<10:
				b = "<=16K"
			case r.logical <= 64<<10:
				b = "<=64K"
			default:
				b = ">64K"
			}
			k := fmt.Sprintf("codec%d/%s", r.codec, b)
			if r.codec == packCodecDeflate || r.codec == packCodecPreset {
				k += fmt.Sprintf("/bt%d", df74FirstBlock(r.stored))
			}
			add(k, r)
			add(fmt.Sprintf("codec%d", r.codec), r)
		}
		keys := make([]string, 0, len(by))
		for k := range by {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			a := by[k]
			t.Logf(`{"store":%q,"class":%q,"n":%d,"logical":%d,"stored":%d,"ratio":%.3f,"mean_logical":%d}`, st[0], k, a.n, a.logical, a.stored,
				float64(a.stored)/float64(max(1, a.logical)), a.logical/max(1, a.n))
		}
	}
}

// df74DecodeSet is the DEFLATE records (codecs 1 and 4) of a store.
func df74DecodeSet(t testing.TB, dir string) ([]df74Rec, int) {
	var out []df74Rec
	total := 0
	for _, r := range df74Records(t, dir) {
		if r.codec == packCodecDeflate || r.codec == packCodecPreset {
			out = append(out, r)
			total += r.logical
		}
	}
	return out, total
}

// TestDF74Decode measures per-record decode throughput of the DEFLATE records
// of each store: inflateExact alone, inflateExact + SHA-256 (the verified
// record read) and the compress/flate reference, best of ZEROS3_DF74_REPS.
func TestDF74Decode(t *testing.T) {
	reps := df19EnvInt("ZEROS3_DF74_REPS", 5)
	for _, st := range df74Stores(t) {
		recs, total := df74DecodeSet(t, st[1])
		if len(recs) == 0 {
			continue
		}
		out := make([]byte, 1<<20)
		measure := func(f func(r df74Rec, dst []byte)) float64 {
			best := math.Inf(1)
			for range reps {
				t0 := time.Now()
				for _, r := range recs {
					f(r, out[:r.logical])
				}
				best = min(best, time.Since(t0).Seconds())
			}
			return best * 1e9 / float64(total)
		}
		for _, r := range recs {
			dst := out[:r.logical]
			mustOK(t, inflateExact(dst, r.stored, r.dict))
			if sha256.Sum256(dst) != r.sum {
				t.Fatal("digest")
			}
		}
		inf := measure(func(r df74Rec, dst []byte) {
			if inflateExact(dst, r.stored, r.dict) != nil {
				t.Fatal("inflate")
			}
		})
		sha := measure(func(r df74Rec, dst []byte) { sha256.Sum256(dst) })
		ref := 0.0
		if os.Getenv("ZEROS3_DF74_REF") != "" {
			ref = measure(func(r df74Rec, dst []byte) {
				if _, err := df19FlateExact(r.stored, r.dict, r.logical); err != nil {
					t.Fatal(err)
				}
			})
		}
		t.Logf(`{"store":%q,"records":%d,"logical":%d,"inflate_ns_b":%.3f,"sha_ns_b":%.3f,"flate_ns_b":%.3f,"per_rec_us":%.2f}`,
			st[0], len(recs), total, inf, sha, ref, inf*float64(total)/float64(len(recs))/1e3)
	}
}

// BenchmarkDF74Decode is TestDF74Decode's inflate loop as a benchmark for
// pprof: ZEROS3_DF74_STORES selects the records.
func BenchmarkDF74Decode(b *testing.B) {
	for _, st := range df74Stores(b) {
		recs, total := df74DecodeSet(b, st[1])
		if os.Getenv("ZEROS3_DF74_CLASS") == "small" {
			var keep []df74Rec
			total = 0
			for _, r := range recs {
				if r.logical <= 4<<10 {
					keep = append(keep, r)
					total += r.logical
				}
			}
			recs = keep
		}
		for _, arm := range []struct {
			name string
			f    func(dst, src, dict []byte) error
		}{{"old", inflateExactDF19}, {"new", inflateExact}} {
			b.Run(st[0]+"/"+arm.name, func(b *testing.B) {
				out := make([]byte, 1<<20)
				b.SetBytes(int64(total))
				for b.Loop() {
					for _, r := range recs {
						if arm.f(out[:r.logical], r.stored, r.dict) != nil {
							b.Fatal("inflate")
						}
					}
				}
			})
		}
	}
}

// TestDF74Encode reports, per store, the encode CPU and stored bytes of the
// store's DEFLATE records' logical content re-encoded at compress/flate levels.
func TestDF74Encode(t *testing.T) {
	for _, st := range df74Stores(t) {
		recs, total := df74DecodeSet(t, st[1])
		var datas [][]byte
		for _, r := range recs {
			d := make([]byte, r.logical)
			if err := inflateExact(d, r.stored, r.dict); err != nil {
				t.Fatal(err)
			}
			datas = append(datas, d)
		}
		{
			var pd pdEncoder
			var dst []byte
			best, size, fails := math.Inf(1), 0, 0
			for range 3 {
				size, fails = 0, 0
				t0 := time.Now()
				for _, d := range datas {
					var ok bool
					dst, ok = pd.Encode(dst[:0], nil, d, len(d)+64)
					if !ok {
						fails++
					}
					size += len(dst)
				}
				best = min(best, time.Since(t0).Seconds())
			}
			t.Logf(`{"store":%q,"level":"pd","records":%d,"logical":%d,"stored":%d,"ratio":%.4f,"enc_ns_b":%.2f,"fails":%d}`, st[0], len(datas), total, size,
				float64(size)/float64(total), best*1e9/float64(total), fails)
		}
		for _, lvl := range []int{1, 2, 3, 4, 5, 6, 9} {
			w, _ := flate.NewWriter(nil, lvl)
			var buf bytes.Buffer
			best, size := math.Inf(1), 0
			for range 3 {
				size = 0
				t0 := time.Now()
				for _, d := range datas {
					buf.Reset()
					w.Reset(&buf)
					w.Write(d)
					w.Close()
					size += buf.Len()
				}
				best = min(best, time.Since(t0).Seconds())
			}
			t.Logf(`{"store":%q,"level":%d,"records":%d,"logical":%d,"stored":%d,"ratio":%.4f,"enc_ns_b":%.2f}`, st[0], lvl, len(datas), total, size,
				float64(size)/float64(total), best*1e9/float64(total))
		}
	}
}

// df74Agree requires inflateExact to make inflateExact's decision and bytes.
func df74Agree(t testing.TB, src, dict []byte, n int) {
	a := make([]byte, n)
	b := make([]byte, n)
	ea := inflateExactDF19(a, src, dict)
	eb := inflateExact(b, src, dict)
	if (ea == nil) != (eb == nil) || ea == nil && !bytes.Equal(a, b) {
		t.Fatalf("disagree: old %v new %v (n %d, src %d)", ea, eb, n, len(src))
	}
	// bounded decodes too
	for _, lim := range []int{n, n + 1, 2*n + 7} {
		oa, ea := inflateIntoDF19(make([]byte, min(lim, 16)), src, dict, lim)
		ob, eb := inflateInto(make([]byte, min(lim, 16)), src, dict, lim)
		if (ea == nil) != (eb == nil) || ea == nil && !bytes.Equal(oa, ob) {
			t.Fatalf("bounded disagree lim %d: old %v new %v", lim, ea, eb)
		}
	}
}

func TestDF74InflateAgrees(t *testing.T) {
	dict := bytes.Repeat([]byte("dictionary context for preset records. "), 900)[:32<<10]
	for _, d := range df19InflateSamples() {
		for _, lvl := range []int{0, 1, 2, 5, 6, 9, flate.HuffmanOnly} {
			for _, dc := range [][]byte{nil, dict} {
				src := df19Deflate(t, d, dc, lvl)
				df74Agree(t, src, dc, len(d))
				df74Agree(t, src, dc, len(d)+1)
				if len(d) > 0 {
					df74Agree(t, src, dc, len(d)-1)
				}
				// corruptions
				r := uint64(len(src)*31 + lvl)
				for k := range 12 {
					if len(src) == 0 {
						break
					}
					c := slices.Clone(src)
					r = r*6364136223846793005 + 1442695040888963407
					i := int(r>>33) % len(c)
					c[i] ^= byte(1 << (k % 8))
					df74Agree(t, c, dc, len(d))
					df74Agree(t, src[:i], dc, len(d))
				}
			}
		}
	}
	if v := os.Getenv("ZEROS3_DF74_STORES"); v != "" {
		for _, st := range df74Stores(t) {
			recs, _ := df74DecodeSet(t, st[1])
			for _, r := range recs {
				df74Agree(t, r.stored, r.dict, r.logical)
			}
			t.Logf("%s: %d records agree", st[0], len(recs))
		}
	}
}

func FuzzDF74Inflate(f *testing.F) {
	for _, d := range df19InflateSamples()[:12] {
		f.Add(df19Deflate(f, d, nil, 6), uint16(len(d)), false)
		f.Add(df19Deflate(f, d, nil, 1), uint16(len(d)), false)
	}
	dict := bytes.Repeat([]byte("dictionary context. "), 2000)[:32<<10]
	f.Fuzz(func(t *testing.T, src []byte, n uint16, useDict bool) {
		var dc []byte
		if useDict {
			dc = dict
		}
		df74Agree(t, src, dc, int(n))
	})
}

// TestDF74BuildAgrees checks infBuild against the DF19 builder on code-length sets:
// every 15-bit input decodes to the same symbol and length (or both bad).
func TestDF74BuildAgrees(t *testing.T) {
	r := uint64(74)
	next := func() uint64 { r = r*6364136223846793005 + 1442695040888963407; return r >> 33 }
	var st infState
	var old o19State
	accepted := 0
	defer func() { t.Logf("accepted %d", accepted) }()
	for iter := range 3000 {
		n := 288
		if iter%3 == 1 {
			n = 30
		}
		lens := make([]uint8, n)
		// random Huffman-like code via package-merge-free approach: random
		// weights and a canonical length assignment from a Kraft-filling walk.
		for i := range lens {
			if next()%4 != 0 {
				lens[i] = uint8(1 + next()%15)
			}
		}
		// make it complete half the time by adjusting
		if iter%2 == 0 {
			var lw []int
			for i := range lens {
				if lens[i] != 0 {
					lw = append(lw, i)
				}
			}
			// assign lengths that are complete: binary-split
			for i := range lens {
				lens[i] = 0
			}
			k := len(lw)
			if k >= 2 {
				// lengths from a random full binary tree with k leaves, depth <= 15
				ls := []uint8{0}
				for len(ls) < k {
					j := int(next()) % len(ls)
					if ls[j] >= 15 {
						continue
					}
					ls[j]++
					ls = append(ls, ls[j])
				}
				for i, s := range lw {
					lens[s] = ls[i]
				}
			}
		}
		tb := uint(infLitBits)
		res := infLitRes[:]
		otb := uint(o19LitBits)
		oent := o19LitEntry
		if n == 30 {
			tb, res, otb, oent = infDistBits, infDistRes[:], o19DistBits, o19DistEntry
		}
		var tbl []uint32
		var otbl []uint32
		if n == 30 {
			tbl, otbl = st.dist[:], old.dist[:]
		} else {
			tbl, otbl = st.lit[:], old.lit[:]
		}
		okN := infBuild(tbl, lens, tb, res, st.sorted[:])
		okO := o19Build(otbl, lens, otb, oent)
		if okN != okO {
			t.Fatalf("iter %d accept differs: new %v old %v lens %v", iter, okN, okO, lens)
		}
		if !okN {
			continue
		}
		accepted++
		for x := range uint64(1 << 15) {
			b := o19Bits{buf: x, n: 64}
			eo := b.sym(otbl, otb)
			lo := 64 - b.n
			bn := infBits{buf: x, n: 64}
			en := bn.sym(tbl, tb)
			// consume codeword only (bits 8-11 hold code length)
			ln := (64 - bn.n) + uint((en>>8)&15)
			badO := eo&o19KindMask == o19KindBad
			badN := en&(infLit|infEOB|infBad) == infBad
			if badO != badN {
				t.Fatalf("iter %d x %x bad differs old %x new %x", iter, x, eo, en)
			}
			if badO {
				continue
			}
			if lo != ln || eo>>16 != en>>16 {
				t.Fatalf("iter %d x %x: old val %d len %d, new val %d len %d (e %x)", iter, x, eo>>16, lo, en>>16, ln, en)
			}
		}
	}
}

// BenchmarkDF74Tables times reading a dynamic header and building its tables
// (first block of every dynamic record) for the incumbent and prototype.
func BenchmarkDF74Tables(b *testing.B) {
	for _, st := range df74Stores(b) {
		recs, _ := df74DecodeSet(b, st[1])
		var heads [][]byte
		for _, r := range recs {
			if df74FirstBlock(r.stored) == 2 {
				heads = append(heads, r.stored)
			}
		}
		b.Run(st[0]+"/old", func(b *testing.B) {
			var s o19State
			for b.Loop() {
				for _, h := range heads {
					br := o19Bits{src: h}
					br.refill()
					br.take(3)
					if !o19Dynamic(&br, &s) {
						b.Fatal("bad")
					}
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(heads)), "ns/block")
		})
		b.Run(st[0]+"/new", func(b *testing.B) {
			var s infState
			for b.Loop() {
				for _, h := range heads {
					br := infBits{src: h}
					br.refill()
					br.take(3)
					if !infDynamic(&br, &s) {
						b.Fatal("bad")
					}
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(heads)), "ns/block")
		})
	}
}

// df74Arms are the decoder variants TestDF74AB alternates.
var df74Arms = map[string]func(dst, src, dict []byte) error{
	"old": inflateExactDF19,
	"new": inflateExact,
}

// TestDF74AB alternates ZEROS3_DF74_ARMS (comma list; repeat a name for an
// A/A control) over ZEROS3_DF74_ROUNDS rounds of the whole record set of each
// store and reports min and median ns per logical byte, with SHA-256 when
// ZEROS3_DF74_SHA is set (the verified record read).
func TestDF74AB(t *testing.T) {
	arms := strings.Split(os.Getenv("ZEROS3_DF74_ARMS"), ",")
	rounds := df19EnvInt("ZEROS3_DF74_ROUNDS", 15)
	withSHA := os.Getenv("ZEROS3_DF74_SHA") != ""
	for _, st := range df74Stores(t) {
		recs, total := df74DecodeSet(t, st[1])
		if f := os.Getenv("ZEROS3_DF74_CLASS"); f != "" {
			var keep []df74Rec
			total = 0
			for _, r := range recs {
				small := r.logical <= 4<<10
				if f == "small" && small || f == "large" && !small {
					keep = append(keep, r)
					total += r.logical
				}
			}
			recs = keep
		}
		out := make([]byte, 1<<20)
		res := make([][]float64, len(arms))
		for round := range rounds {
			for k := range arms {
				a := (k + round) % len(arms)
				f := df74Arms[arms[a]]
				t0 := time.Now()
				for _, r := range recs {
					if f(out[:r.logical], r.stored, r.dict) != nil {
						t.Fatal("inflate")
					}
					if withSHA {
						sha256.Sum256(out[:r.logical])
					}
				}
				res[a] = append(res[a], float64(time.Since(t0).Nanoseconds())/float64(total))
			}
		}
		for a, name := range arms {
			v := slices.Clone(res[a])
			slices.Sort(v)
			t.Logf(`{"store":%q,"arm":%q,"slot":%d,"records":%d,"logical":%d,"min_ns_b":%.3f,"med_ns_b":%.3f,"sha":%v}`, st[0], name, a, len(recs), total, v[0], v[len(v)/2], withSHA)
		}
	}
}

// BenchmarkDF74EncodePD times pdEncoder over a store's DEFLATE record contents.
func BenchmarkDF74EncodePD(b *testing.B) {
	for _, st := range df74Stores(b) {
		recs, total := df74DecodeSet(b, st[1])
		var datas [][]byte
		for _, r := range recs {
			d := make([]byte, r.logical)
			if err := inflateExact(d, r.stored, r.dict); err != nil {
				b.Fatal(err)
			}
			datas = append(datas, d)
		}
		b.Run(st[0], func(b *testing.B) {
			var pd pdEncoder
			var dst []byte
			b.SetBytes(int64(total))
			for b.Loop() {
				for _, d := range datas {
					dst, _ = pd.Encode(dst[:0], nil, d, len(d)+64)
				}
			}
		})
	}
}

// TestDF74EncodeSweep reports pdEncoder's stored bytes and CPU over a store's
// DEFLATE record contents for chain/lazy/nice settings (ZEROS3_DF74_PD:
// semicolon-separated chain,dictChain,nice,lazy), against compress/flate 6.
func TestDF74EncodeSweep(t *testing.T) {
	sets := strings.Split(cmp72(os.Getenv("ZEROS3_DF74_PD"), "16,16,128,32;8,8,64,16;4,4,32,8"), ";")
	for _, st := range df74Stores(t) {
		recs, total := df74DecodeSet(t, st[1])
		var datas [][]byte
		for _, r := range recs {
			if r.logical <= 4<<10 && os.Getenv("ZEROS3_DF74_ALLSIZES") == "" {
				continue // small records keep their preset coder
			}
			d := make([]byte, r.logical)
			if err := inflateExact(d, r.stored, r.dict); err != nil {
				t.Fatal(err)
			}
			datas = append(datas, d)
		}
		total = 0
		for _, d := range datas {
			total += len(d)
		}
		run := func(name string, enc func(d []byte) []byte) {
			best, size := math.Inf(1), 0
			var outs [][]byte
			for range 3 {
				size = 0
				outs = outs[:0]
				t0 := time.Now()
				for _, d := range datas {
					o := enc(d)
					size += min(len(o), len(d))
					outs = append(outs, slices.Clone(o))
				}
				best = min(best, time.Since(t0).Seconds())
			}
			dec, dbuf := math.Inf(1), make([]byte, 1<<20)
			for range 5 {
				t0 := time.Now()
				for i, o := range outs {
					if inflateExact(dbuf[:len(datas[i])], o, nil) != nil {
						t.Fatal("decode")
					}
				}
				dec = min(dec, time.Since(t0).Seconds())
			}
			t.Logf(`{"store":%q,"coder":%q,"records":%d,"logical":%d,"stored":%d,"ratio":%.4f,"enc_ns_b":%.2f,"dec_ns_b":%.3f}`, st[0], name, len(datas), total, size,
				float64(size)/float64(total), best*1e9/float64(total), dec*1e9/float64(total))
		}
		w, _ := flate.NewWriter(nil, 6)
		var buf bytes.Buffer
		run("flate6", func(d []byte) []byte {
			buf.Reset()
			w.Reset(&buf)
			w.Write(d)
			w.Close()
			return buf.Bytes()
		})
		for _, set := range sets {
			var p pdParams
			fmt.Sscanf(set, "%d,%d,%d,%d", &p.chain, &p.dictChain, &p.nice, &p.lazy)
			var pd pdEncoder
			pd.P = p
			var dst []byte
			run("pd"+set, func(d []byte) []byte {
				dst, _ = pd.Encode(dst[:0], nil, d, 2*len(d)+64)
				return dst
			})
		}
	}
}

// TestDF74BuildFiles builds a store at ZEROS3_DF74_STORE from the files listed
// in ZEROS3_DF74_FILES (one path per line; at most 4 MiB each), seals its
// segments and runs one online pass with raw recompression and an unlimited
// budget, as TestDF72Build does for its workloads.
func TestDF74BuildFiles(t *testing.T) {
	list, dir := os.Getenv("ZEROS3_DF74_FILES"), os.Getenv("ZEROS3_DF74_STORE")
	if list == "" || dir == "" {
		t.Skip("set ZEROS3_DF74_FILES and ZEROS3_DF74_STORE")
	}
	b, err := os.ReadFile(list)
	mustOK(t, err)
	os.RemoveAll(dir)
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	var logical int64
	for i, p := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		body, err := os.ReadFile(p)
		if err != nil || len(body) == 0 || len(body) > 4<<20 {
			continue
		}
		_, err = s.PutObject("b", fmt.Sprintf("f/%06d", i), body, "application/octet-stream", nil)
		mustOK(t, err)
		logical += int64(len(body))
	}
	s.sealSegments()
	o := defaultMaintOptions()
	o.RecompressRaw, o.MaxRewriteBytes, o.MaxSourcePacks = true, 1<<40, 0
	_, err = s.maintainOnline(context.Background(), o)
	mustOK(t, err)
	mustOK(t, s.Close())
	a, al, f := df72Phys(t, dir)
	t.Logf(`{"store":%q,"logical":%d,"apparent":%d,"alloc":%d,"files":%d}`, filepath.Base(dir), logical, a, al, f)
}

// TestDF74InflateConcurrent decodes small (pooled scratch) and large records
// from many goroutines and requires exact bytes: the pooled state, its scratch
// output and padded input are owned by one decode at a time.
func TestDF74InflateConcurrent(t *testing.T) {
	dict := bytes.Repeat([]byte("dictionary context for preset records. "), 900)[:32<<10]
	type tc struct{ data, src, dict []byte }
	var cases []tc
	for i, d := range df19InflateSamples() {
		var dc []byte
		if i%2 == 1 {
			dc = dict
		}
		cases = append(cases, tc{d, df19Deflate(t, d, dc, 6), dc})
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range 200 {
				c := cases[(g*7+k)%len(cases)]
				out := make([]byte, len(c.data))
				if err := inflateExact(out, c.src, c.dict); err != nil || !bytes.Equal(out, c.data) {
					errs <- fmt.Errorf("exact case %d: %v", (g*7+k)%len(cases), err)
					return
				}
				b, err := inflateBounded(c.src, c.dict, len(c.data))
				if err != nil || !bytes.Equal(b, c.data) {
					errs <- fmt.Errorf("bounded case %d: %v", (g*7+k)%len(cases), err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

// TestDF74Reblock rewrites every pack of the closed store ZEROS3_DF74_STORE as
// restartable records of 1<<ZEROS3_DF74_BLOCKLOG byte blocks (codec 2), so
// authenticated span reads can be measured.
func TestDF74Reblock(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF74_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF74_STORE")
	}
	res := b5Repack(t, dir, repackOptions{BlockLog: uint8(df19EnvInt("ZEROS3_DF74_BLOCKLOG", 14))})
	a, _, f := df72Phys(t, dir)
	t.Logf(`{"store":%q,"packs_written":%d,"apparent":%d,"files":%d}`, filepath.Base(dir), res.PacksWritten, a, f)
}
