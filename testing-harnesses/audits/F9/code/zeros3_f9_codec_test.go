//go:build f9codec

package main

// F9 matched codec accounting (audit harness, not a regression test).
//
//	F9_CORPUS=dir F9_FILES=a,b,... F9_OUT=out.jsonl go test -tags f9codec -run TestF9Codec -timeout 0 .
//
// Every object is cut two ways and every cut is coded by every coder, so all codecs see identical bytes:
//
// (F9_BLOCK changes the block size of both; the geometry names keep their 64 KiB labels.)
//
//	fixed64  independent 64 KiB blocks over the whole object (DF23 refcodecs.py geometry)
//	cdc64    the engine's CDC v1 chunks, each chunk a record of 64 KiB blocks (DF23 Go geometry / codec 6)
//
// Per block the receipt holds the coded length (0 = the coder could not shrink it, stored raw), so the
// Python side applies one charging rule to all coders. LZRC variants change only encoder search knobs
// (Depth, Nice); the stream format and decoder are unchanged. lzrc-whole codes each object as one block
// (no restarts) as the same-coder restart oracle. Every LZRC and DEFLATE block is decoded and compared.

import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

type f9Coder struct {
	name   string
	encode func(blk []byte) []byte // nil when not smaller than blk
	decode func(dst, src []byte) error
}

func f9Coders() []f9Coder {
	fw, _ := flate.NewWriter(nil, packDeflateLevel)
	var fb packCompressorBuf
	lz := func(depth, nice int) f9Coder {
		e := newLZRCEncoder()
		e.Depth, e.Nice = depth, nice
		name := "lzrc"
		if depth != 16 || nice != 48 {
			name = "lzrc-d" + itoa(depth) + "n" + itoa(nice)
		}
		return f9Coder{name, func(blk []byte) []byte {
			out, ok := e.encodeBlock(nil, blk, len(blk)-1)
			if !ok {
				return nil
			}
			return out
		}, func(dst, src []byte) error {
			var m lzrcModel
			m.reset()
			return lzrcDecode(dst, 0, src, &m)
		}}
	}
	cs := []f9Coder{{"deflate6", func(blk []byte) []byte {
		fb.b, fb.limit = fb.b[:0], len(blk)-1
		fw.Reset(&fb)
		if _, err := fw.Write(blk); err != nil || fw.Close() != nil {
			return nil
		}
		return bytes.Clone(fb.b)
	}, func(dst, src []byte) error { return inflateExact(dst, src, nil) }},
		lz(16, 48)}
	if os.Getenv("F9_VARIANTS") != "0" {
		cs = append(cs, lz(64, 128), lz(256, 273))
	}
	return cs
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestF9Codec(t *testing.T) {
	dir, out := os.Getenv("F9_CORPUS"), os.Getenv("F9_OUT")
	if dir == "" || out == "" {
		t.Skip("set F9_CORPUS, F9_FILES, F9_OUT")
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	mustOKTB(t, err)
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, name := range strings.Split(os.Getenv("F9_FILES"), ",") {
		data, err := os.ReadFile(filepath.Join(dir, name))
		mustOKTB(t, err)
		bs := 64 << 10 // F9_BLOCK overrides the block size (both geometries)
		if v, err := strconv.Atoi(os.Getenv("F9_BLOCK")); err == nil && v > 0 {
			bs = v
		}
		var cdc []int
		for d := data; len(d) > 0; {
			n := findCDCBoundary(d, true)
			cdc, d = append(cdc, n), d[n:]
		}
		geoms := map[string][][]byte{}
		for i := 0; i < len(data); i += bs {
			geoms["fixed64"] = append(geoms["fixed64"], data[i:min(len(data), i+bs)])
		}
		var recBlocks []int // blocks per CDC record, in order
		at := 0
		for _, n := range cdc {
			ch := data[at : at+n]
			at += n
			k := 0
			for i := 0; i < len(ch); i += bs {
				geoms["cdc64"] = append(geoms["cdc64"], ch[i:min(len(ch), i+bs)])
				k++
			}
			recBlocks = append(recBlocks, k)
		}
		mustOKTB(t, enc.Encode(map[string]any{"kind": "object", "object": name, "logical": len(data),
			"cdc_chunks": cdc, "cdc_record_blocks": recBlocks, "go": runtime.Version(), "block": bs}))
		for _, c := range f9Coders() {
			for _, g := range []string{"fixed64", "cdc64"} {
				blocks := geoms[g]
				lens := make([]int, len(blocks))
				encs := make([][]byte, len(blocks))
				t0 := time.Now()
				for i, b := range blocks {
					if e := c.encode(b); e != nil {
						lens[i], encs[i] = len(e), e
					}
				}
				es := time.Since(t0).Seconds()
				t1 := time.Now()
				var dec int64
				for i, b := range blocks {
					if encs[i] == nil {
						continue
					}
					dst := make([]byte, len(b))
					if err := c.decode(dst, encs[i]); err != nil || !bytes.Equal(dst, b) {
						t.Fatalf("%s %s %s block %d: decode mismatch: %v", name, c.name, g, i, err)
					}
					dec += int64(len(b))
				}
				ds := time.Since(t1).Seconds()
				mustOKTB(t, enc.Encode(map[string]any{"kind": "cell", "object": name, "codec": c.name, "geom": g,
					"block_lens": lens, "encode_s": es, "decode_s": ds, "decoded_bytes": dec}))
				t.Logf("%s %s %s enc %.2fs dec %.2fs", name, c.name, g, es, ds)
			}
		}
		// Restart oracle for the same coder: the whole object as one LZRC block (window = object).
		e := newLZRCEncoder()
		t0 := time.Now()
		w, ok := e.encodeBlock(nil, data, len(data)-1)
		es := time.Since(t0).Seconds()
		n := len(data)
		if ok {
			n = len(w)
			dst := make([]byte, len(data))
			var m lzrcModel
			m.reset()
			if err := lzrcDecode(dst, 0, w, &m); err != nil || !bytes.Equal(dst, data) {
				t.Fatalf("%s lzrc-whole decode mismatch: %v", name, err)
			}
		}
		mustOKTB(t, enc.Encode(map[string]any{"kind": "whole", "object": name, "codec": "lzrc-whole", "stored": n, "encode_s": es}))
	}
}
