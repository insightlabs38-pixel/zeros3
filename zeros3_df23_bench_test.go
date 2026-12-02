package main

import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF23 codec measurements (opt-in: ZEROS3_DF23_BENCH=1). Objects of the DF23
// corpus (ZEROS3_DF23_CORPUS, set ZEROS3_DF23_SET) are cut by the engine's
// CDC; each chunk is one record, coded whole or as restartable blocks.
// Receipts are JSON lines appended to ZEROS3_DF23_OUT; cells already present
// are skipped, so an interrupted run resumes.

type df23Object struct {
	name, category string
	data           []byte
}

func df23Corpus(t *testing.T) []df23Object {
	dir, set := os.Getenv("ZEROS3_DF23_CORPUS"), os.Getenv("ZEROS3_DF23_SET")
	if dir == "" || set == "" {
		t.Skip("ZEROS3_DF23_CORPUS and ZEROS3_DF23_SET are required")
	}
	table, err := os.ReadFile("testing-harnesses/deep-frontier/DF23/corpus.tsv")
	if err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("ZEROS3_DF23_ONLY")
	var objs []df23Object
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		f := strings.Split(line, "\t")
		if f[2] != set || only != "" && !strings.Contains(f[0], only) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, f[0]))
		if err != nil {
			t.Fatal(err)
		}
		objs = append(objs, df23Object{f[0], f[1], data})
	}
	return objs
}

func df23Chunks(data []byte) [][]byte {
	var out [][]byte
	for len(data) > 0 {
		n := findCDCBoundary(data, true)
		out, data = append(out, data[:n]), data[n:]
	}
	return out
}

type df23Receipts struct {
	path string
	seen map[string]bool
}

func openDF23Receipts(t *testing.T) *df23Receipts {
	r := &df23Receipts{path: os.Getenv("ZEROS3_DF23_OUT"), seen: map[string]bool{}}
	if r.path == "" {
		t.Skip("ZEROS3_DF23_OUT is required")
	}
	if data, err := os.ReadFile(r.path); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			var v struct{ Cell string }
			if json.Unmarshal([]byte(l), &v) == nil {
				r.seen[v.Cell] = true
			}
		}
	}
	return r
}

func (r *df23Receipts) add(t *testing.T, cell string, v map[string]any) {
	v["cell"], v["rev"], v["go"], v["cpus"] = cell, os.Getenv("ZEROS3_DF23_REV"), runtime.Version(), runtime.NumCPU()
	v["set"] = os.Getenv("ZEROS3_DF23_SET")
	b, _ := json.Marshal(v)
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(b, '\n'))
	f.Close()
	t.Logf("%s", b)
}

// df23Coder codes one block (nil: not smaller, store raw) and decodes it.
type df23Coder struct {
	name   string
	encode func(blk []byte) []byte
	decode func(dst, src []byte) error
}

func df23Coders() []df23Coder {
	fw, _ := flate.NewWriter(nil, packDeflateLevel)
	var fb packCompressorBuf
	e := newLZRCEncoder()
	return []df23Coder{
		{"deflate6", func(blk []byte) []byte {
			fb.b, fb.limit = fb.b[:0], len(blk)-1
			fw.Reset(&fb)
			if _, err := fw.Write(blk); err != nil || fw.Close() != nil {
				return nil
			}
			return bytes.Clone(fb.b)
		}, func(dst, src []byte) error { return inflateExact(dst, src, nil) }},
		{"lzrc", func(blk []byte) []byte {
			out, ok := e.encodeBlock(nil, blk, len(blk)-1)
			if !ok {
				return nil
			}
			return out
		}, func(dst, src []byte) error {
			var m lzrcModel
			m.reset()
			return lzrcDecode(dst, 0, src, &m)
		}},
	}
}

// TestDF23BenchCodecs: stored bytes, encode and decode CPU per corpus object,
// codec and block size (0: the whole chunk is one block, no table).
func TestDF23BenchCodecs(t *testing.T) {
	if os.Getenv("ZEROS3_DF23_BENCH") == "" {
		t.Skip("set ZEROS3_DF23_BENCH=1")
	}
	rec := openDF23Receipts(t)
	objs := df23Corpus(t)
	blocks := []int{0, 16 << 10, 64 << 10}
	if v := os.Getenv("ZEROS3_DF23_BLOCKS"); v != "" {
		blocks = nil
		for _, f := range strings.Split(v, ",") {
			var k int
			fmt.Sscan(f, &k)
			blocks = append(blocks, k<<10)
		}
	}
	for _, o := range objs {
		chunks := df23Chunks(o.data)
		for _, c := range df23Coders() {
			for _, bs := range blocks {
				cell := fmt.Sprintf("codec/%s/%s/%d", o.name, c.name, bs>>10)
				if rec.seen[cell] {
					continue
				}
				var stored, table, rawRecs, blocksN int64
				type coded struct {
					src []byte
					enc []byte
				}
				var all []coded
				t0 := time.Now()
				for _, ch := range chunks {
					step := bs
					if step == 0 {
						step = len(ch)
					}
					var recStored int64
					var recBlocks []coded
					for i := 0; i < len(ch); i += step {
						blk := ch[i:min(len(ch), i+step)]
						enc := c.encode(blk)
						if enc == nil {
							recStored += int64(len(blk))
						} else {
							recStored += int64(len(enc))
						}
						recBlocks = append(recBlocks, coded{blk, enc})
					}
					var tbl int64
					if len(recBlocks) > 1 {
						tbl = packBlockHeader + int64(len(recBlocks))*packBlockEntry
					}
					// The record rule: at least 1/16 smaller than raw, table included.
					if recStored+tbl > int64(len(ch))-max(1, int64(len(ch))/16) {
						stored += int64(len(ch))
						rawRecs++
						continue
					}
					stored += recStored
					table += tbl
					blocksN += int64(len(recBlocks))
					all = append(all, recBlocks...)
				}
				enc := time.Since(t0)
				t1 := time.Now()
				var decoded int64
				for _, b := range all {
					if b.enc == nil {
						continue
					}
					dst := make([]byte, len(b.src))
					if err := c.decode(dst, b.enc); err != nil || !bytes.Equal(dst, b.src) {
						t.Fatalf("%s: %s decode failed: %v", cell, c.name, err)
					}
					decoded += int64(len(b.src))
				}
				dec := time.Since(t1)
				rec.add(t, cell, map[string]any{"object": o.name, "category": o.category, "codec": c.name, "block": bs,
					"logical": len(o.data), "chunks": len(chunks), "stored": stored, "table": table, "raw_records": rawRecs,
					"blocks": blocksN, "encode_s": enc.Seconds(), "decode_s": dec.Seconds(), "decoded": decoded})
			}
		}
	}
}

// TestDF23BenchDict: restartable blocks with a pack dictionary. Chunks are
// grouped into 32 MiB packs in arrival order; each pack trains its dictionary
// from its own records (trainPackDict, the B5 sampler, at most dictMax bytes).
// Every dictionary copy the format stores is charged: codec 2 stores two raw
// copies; an LZRC dictionary is stored once coded and once as a copy.
// Variants: deflate (codec 2 today), lzrc cold model with the dictionary in
// the window, and lzrc whose blocks start from the model its dictionary's
// decode leaves (warm).
func TestDF23BenchDict(t *testing.T) {
	if os.Getenv("ZEROS3_DF23_BENCH") == "" {
		t.Skip("set ZEROS3_DF23_BENCH=1")
	}
	rec := openDF23Receipts(t)
	bs := 16 << 10
	if v := os.Getenv("ZEROS3_DF23_BLOCK"); v != "" {
		fmt.Sscan(v, &bs)
		bs <<= 10
	}
	for _, o := range df23Corpus(t) {
		chunks := df23Chunks(o.data)
		for _, variant := range []string{"deflate-dict", "lzrc-nodict", "lzrc-window", "lzrc-warm", "lzrc-warm64"} {
			cell := fmt.Sprintf("dict/%s/%s/%d", o.name, variant, bs>>10)
			if rec.seen[cell] {
				continue
			}
			var stored, dictBytes, table int64
			var encT, decT time.Duration
			for p0 := 0; p0 < len(chunks); {
				var size, p1 int
				for p1 = p0; p1 < len(chunks) && size < 32<<20; p1++ {
					size += len(chunks[p1])
				}
				pack := chunks[p0:p1]
				p0 = p1
				dict := trainPackDict(pack)
				if variant == "lzrc-warm64" {
					saved := packDictMaxBytes
					dict = df23TrainDict(pack, 64<<10)
					_ = saved
				}
				if variant == "lzrc-nodict" {
					dict = nil
				}
				t0 := time.Now()
				e := newLZRCEncoder()
				var model *lzrcModel
				var dictCoded []byte
				if dict != nil && variant != "deflate-dict" {
					e.setDict(nil, nil)
					dictCoded, _ = e.encodeBlock(nil, dict, len(dict)+len(dict)/8+64)
					if strings.HasPrefix(variant, "lzrc-warm") {
						var m lzrcModel
						m.reset()
						if err := lzrcDecode(slices.Clone(dict), 0, dictCoded, &m); err != nil {
							t.Fatal(err)
						}
						model = &m
					}
					e.setDict(dict, model)
					dictBytes += 2 * int64(len(dictCoded))
				} else if dict != nil {
					dictBytes += 2 * int64(len(dict))
				}
				fw, _ := flate.NewWriterDict(nil, packDeflateLevel, dict)
				var fb packCompressorBuf
				type blk struct{ src, enc []byte }
				var blocks []blk
				for _, ch := range pack {
					var rs int64
					var rb []blk
					for i := 0; i < len(ch); i += bs {
						b := ch[i:min(len(ch), i+bs)]
						var enc []byte
						if variant == "deflate-dict" {
							fb.b, fb.limit = fb.b[:0], len(b)-1
							fw.Reset(&fb)
							if _, err := fw.Write(b); err == nil && fw.Close() == nil {
								enc = bytes.Clone(fb.b)
							}
						} else if out, ok := e.encodeBlock(nil, b, len(b)-1); ok {
							enc = out
						}
						rs += int64(max(len(enc), len(b)*btoi(enc == nil)))
						rb = append(rb, blk{b, enc})
					}
					var tbl int64
					if len(rb) > 1 {
						tbl = packBlockHeader + int64(len(rb))*packBlockEntry
					}
					if rs+tbl > int64(len(ch))-max(1, int64(len(ch))/16) {
						stored += int64(len(ch))
						continue
					}
					stored += rs
					table += tbl
					blocks = append(blocks, rb...)
				}
				encT += time.Since(t0)
				t1 := time.Now()
				win := make([]byte, len(dict)+bs)
				copy(win, dict)
				for _, b := range blocks {
					if b.enc == nil {
						continue
					}
					var err error
					if variant == "deflate-dict" {
						err = inflateExact(win[:len(b.src)], b.enc, dict)
						if err == nil && !bytes.Equal(win[:len(b.src)], b.src) {
							err = fmt.Errorf("mismatch")
						}
					} else {
						var m lzrcModel
						if model != nil {
							m = *model
						} else {
							m.reset()
						}
						w := win[:len(dict)+len(b.src)]
						err = lzrcDecode(w, len(dict), b.enc, &m)
						if err == nil && !bytes.Equal(w[len(dict):], b.src) {
							err = fmt.Errorf("mismatch")
						}
					}
					if err != nil {
						t.Fatalf("%s: %v", cell, err)
					}
				}
				decT += time.Since(t1)
			}
			rec.add(t, cell, map[string]any{"object": o.name, "category": o.category, "variant": variant, "block": bs,
				"logical": len(o.data), "stored": stored, "table": table, "dict": dictBytes,
				"total": stored + table + dictBytes, "encode_s": encT.Seconds(), "decode_s": decT.Seconds()})
		}
	}
}

// df23TrainDict is trainPackDict with a larger bound: eight 128-byte samples per record.
func df23TrainDict(recs [][]byte, max int) []byte {
	const sample, per = 128, 8
	var dict []byte
	for _, r := range recs {
		if len(r) <= sample*per {
			dict = append(dict, r...)
			continue
		}
		for j := range per {
			o := (2*j+1)*len(r)/(2*per) - sample/2
			dict = append(dict, r[o:o+sample]...)
		}
	}
	if len(dict) > max {
		dict = dict[len(dict)-max:]
	}
	return dict
}

// df23Entropy is n·H of the byte histogram h (bits) plus a code-length table of
// 4 bits per present symbol and 8 bits of header: what a semi-static order-0
// code of those bytes costs at best (empirical entropy, not a bound).
func df23Entropy(h *[256]int64) float64 {
	var n float64
	for _, k := range h {
		n += float64(k)
	}
	if n == 0 {
		return 0
	}
	bits := 8.0
	for _, k := range h {
		if k > 0 {
			bits += -float64(k)*math.Log2(float64(k)/n) + 4
		}
	}
	return bits
}

// TestDF23BenchEntropy attributes LZRC's coded bits per information source on
// 64 KiB independent blocks of each corpus object (first 8 MiB): literals,
// literals coded against a repeat's prediction, new matches (length and
// distance), repeat matches and short repeats. It compares LZRC's adaptive
// literal cost with semi-static order-0 and order-1 (3-bit previous-byte
// context, LZRC's) codes of the same literals, tables charged per block, and
// reports DEFLATE-6 on the same blocks.
func TestDF23BenchEntropy(t *testing.T) {
	if os.Getenv("ZEROS3_DF23_BENCH") == "" {
		t.Skip("set ZEROS3_DF23_BENCH=1")
	}
	rec := openDF23Receipts(t)
	const bs = 64 << 10
	for _, o := range df23Corpus(t) {
		cell := "entropy/" + o.name
		if rec.seen[cell] {
			continue
		}
		data := o.data[:min(len(o.data), 8<<20)]
		e := newLZRCEncoder()
		x := &lzrcStats{}
		var lzrcBytes, deflBytes, rawBytes int64
		var o0, o1, raw0 float64
		fw, _ := flate.NewWriter(nil, packDeflateLevel)
		var fb packCompressorBuf
		for i := 0; i < len(data); i += bs {
			blk := data[i:min(len(data), i+bs)]
			var rh [256]int64
			for _, c := range blk {
				rh[c]++
			}
			raw0 += df23Entropy(&rh)
			x.LitBytes, x.LitPrev = x.LitBytes[:0], x.LitPrev[:0]
			e.stats = x
			out, ok := e.encodeBlock(nil, blk, len(blk)+len(blk)/8+64)
			e.stats = nil
			if !ok {
				t.Fatal("encoder gave up")
			}
			lzrcBytes += int64(len(out))
			var h0 [256]int64
			var h1 [8][256]int64
			for k, c := range x.LitBytes {
				h0[c]++
				h1[x.LitPrev[k]>>5][c]++
			}
			o0 += df23Entropy(&h0)
			for c := range h1 {
				o1 += df23Entropy(&h1[c])
			}
			fb.b, fb.limit = fb.b[:0], 1<<30
			fw.Reset(&fb)
			fw.Write(blk)
			fw.Close()
			deflBytes += int64(min(len(fb.b), len(blk)))
			rawBytes += int64(len(blk))
		}
		lit := x.LitBits + x.MatchedLitBits
		total := lit + x.MatchBits + x.RepBits + x.ShortBits
		rec.add(t, cell, map[string]any{"object": o.name, "category": o.category, "logical": rawBytes,
			"lzrc_bytes": lzrcBytes, "deflate_bytes": deflBytes, "raw_order0_bytes": raw0 / 8,
			"price_bytes": total / 8, "lit_bytes": x.LitBits / 8, "matched_lit_bytes": x.MatchedLitBits / 8,
			"match_bytes": x.MatchBits / 8, "rep_bytes": x.RepBits / 8, "short_bytes": x.ShortBits / 8,
			"len_bytes": x.LenBits / 8, "dist_bytes": x.DistBits / 8,
			"literals": x.Lits + x.MatchedLits, "matched_literals": x.MatchedLits, "matches": x.Matches, "match_len": x.MatchLen,
			"reps": x.Reps, "rep_len": x.RepLen, "shorts": x.Shorts,
			"static_o0_literal_bytes": o0 / 8, "static_o1_literal_bytes": o1 / 8})
	}
}
