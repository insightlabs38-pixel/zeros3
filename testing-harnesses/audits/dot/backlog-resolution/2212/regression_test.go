package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"hash/crc32"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func deflateGo1272212(p, dict []byte, level, writeChunk int) ([]byte, error) {
	var b bytes.Buffer
	var w *flate.Writer
	var e error
	if len(dict) != 0 {
		w, e = flate.NewWriterDict(&b, level, dict)
	} else {
		w, e = flate.NewWriter(&b, level)
	}
	if e != nil {
		return nil, e
	}
	for len(p) > 0 {
		n := min(len(p), writeChunk)
		if _, e = w.Write(p[:n]); e != nil {
			return nil, e
		}
		p = p[n:]
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func parseGo1272212(raw, dict []byte) (*repDFStream, error) {
	repDFinitFixed()
	s := &repDFStream{Plain: bytes.Clone(dict)}
	p := repDFparser{br: repDFbitReader{data: raw}, opt: repDFOptions{}.norm(), s: s}
	e := p.run()
	return s, e
}

// The Huffman writer may combine multiple compressor windows under one DEFLATE
// block header. Slice decoded token decisions by actual 65535-byte compressor
// position, not by bitstream block header.
type goWindow2212 struct {
	tokens []repDFToken
	stored bool
	n      int
}

func windows2212(st *repDFStream, prefix, rawLen int) (map[int]goWindow2212, error) {
	const block = 65535
	out := map[int]goWindow2212{}
	for _, b := range st.Blocks {
		pos := b.PlainOff - prefix
		if b.PlainLen == 0 {
			continue
		}
		if pos < 0 || pos+b.PlainLen > rawLen {
			return nil, fmt.Errorf("block outside plain span")
		}
		if b.Kind == repDFStored {
			for rem := b.PlainLen; rem > 0; {
				key := pos / block
				take := min(rem, block-pos%block)
				q := out[key]
				q.stored = true
				q.n += take
				out[key] = q
				pos += take
				rem -= take
			}
		} else {
			for _, x := range b.Tokens {
				n := repIRtokenPlain(x)
				if pos%block+n > block {
					return nil, fmt.Errorf("token crosses compressor window at %d length %d", pos, n)
				}
				key := pos / block
				q := out[key]
				q.tokens = append(q.tokens, x)
				q.n += n
				out[key] = q
				pos += n
			}
		}
	}
	for i, q := range out {
		if q.n != min(block, rawLen-i*block) {
			return nil, fmt.Errorf("window %d length %d", i, q.n)
		}
	}
	return out, nil
}

// Translate frozen semantic tokens to exact usual DEFLATE code and extra bits.
func nativeToken2212(t f27Token) (repDFToken, error) {
	if uint32(t)>>31 == 0 {
		return repDFLiteral(byte(t)), nil
	}
	n := int((uint32(t) >> 16) & 0x7fff)
	d := int(uint32(t)&0xffff) + 1
	// Length 258 always takes the special terminal code in the official encoder.
	li := -1
	if n == 258 {
		li = 28
	} else {
		for i, v := range repDFlenBase {
			if i >= 28 {
				break
			}
			if n >= v && n < v+(1<<repDFlenExtra[i]) {
				li = i
				break
			}
		}
	}
	di := -1
	for i, v := range repDFdistBase {
		if d >= v && d < v+(1<<repDFdistExtr[i]) {
			di = i
			break
		}
	}
	if li < 0 || di < 0 {
		return 0, fmt.Errorf("token outside native DEFLATE range length=%d distance=%d", n, d)
	}
	return repDFMatch(257+li, uint32(n-repDFlenBase[li]), di, uint32(d-repDFdistBase[di])), nil
}

// Recipe is test-only and never admitted under an existing store tag.
type snap2212 struct {
	tail  []byte
	masks []byte
}

func captureFrozen2212(e *f27FastEncL6) (snap2212, error) {
	start := max(len(e.hist)-f27MaxMatchOffset, 0)
	tail := e.hist[start:]
	w := (len(tail) + 7) / 8
	x := snap2212{bytes.Clone(tail), make([]byte, w*3)}
	mark := func(off int32, key, wh, n int) error {
		pos := int(off-e.cur) - start
		if pos < 0 || pos >= len(tail) {
			return nil
		}
		if pos+n > len(tail) {
			return fmt.Errorf("hash body")
		}
		var v uint64
		for j := 0; j < n; j++ {
			v |= uint64(tail[pos+j]) << uint(8*j)
		}
		if int(f27HashLen(v, f27TableBits, uint8(n))) != key {
			return fmt.Errorf("actual key")
		}
		x.masks[wh*w+pos/8] |= 1 << uint(pos%8)
		return nil
	}
	for i := range e.table {
		if e := mark(e.table[i].offset, i, 0, 4); e != nil {
			return x, e
		}
		if e := mark(e.bTable[i].cur.offset, i, 1, 7); e != nil {
			return x, e
		}
		if e := mark(e.bTable[i].prev.offset, i, 2, 7); e != nil {
			return x, e
		}
	}
	return x, nil
}
func restoreFrozen2212(x snap2212) (*f27FastEncL6, error) {
	e := &f27FastEncL6{f27FastGen: f27FastGen{cur: 1 << 20, hist: make([]byte, len(x.tail), f27AllocHistory)}}
	copy(e.hist, x.tail)
	w := (len(x.tail) + 7) / 8
	if len(x.masks) != 3*w {
		return nil, fmt.Errorf("snapshot geometry")
	}
	for wh := 0; wh < 3; wh++ {
		n := 4
		if wh != 0 {
			n = 7
		}
		for i, b := range x.masks[wh*w : (wh+1)*w] {
			for b != 0 {
				j := bits.TrailingZeros8(b)
				b &= b - 1
				pos := 8*i + j
				if pos+n > len(x.tail) {
					return nil, fmt.Errorf("snapshot position")
				}
				var v uint64
				for k := 0; k < n; k++ {
					v |= uint64(x.tail[pos+k]) << uint(8*k)
				}
				h := f27HashLen(v, f27TableBits, uint8(n))
				var dst *f27TableEntry
				switch wh {
				case 0:
					dst = &e.table[h]
				case 1:
					dst = &e.bTable[h].cur
				case 2:
					dst = &e.bTable[h].prev
				}
				if dst.offset != 0 {
					return nil, fmt.Errorf("duplicate slot")
				}
				dst.offset = e.cur + int32(pos)
			}
		}
	}
	return e, nil
}
func prime2212(b []byte, i int) (snap2212, error) {
	f := &f27FastEncL6{f27FastGen: f27FastGen{cur: f27MaxStoreBlockSize}}
	var tok f27Tokens
	for j := max(0, i-2*f27MaxStoreBlockSize); j < i; j += f27MaxStoreBlockSize {
		tok.reset()
		f.encode(&tok, b[j:j+f27MaxStoreBlockSize])
	}
	return captureFrozen2212(f)
}
func correction2212(a, g snap2212) ([]byte, error) {
	if !bytes.Equal(a.tail, g.tail) || len(a.masks) != len(g.masks) {
		return nil, fmt.Errorf("dictionary mismatch")
	}
	var out []byte
	last := -1
	for i, b := range a.masks {
		if v := b ^ g.masks[i]; v != 0 {
			out = binary.AppendUvarint(out, uint64(i-last))
			out = append(out, v)
			last = i
		}
	}
	return out, nil
}
func applyCorrection2212(g snap2212, p []byte) (snap2212, error) {
	last := -1
	for len(p) > 0 {
		n, k := binary.Uvarint(p)
		if k <= 0 || n == 0 || n > uint64(len(g.masks)) || k >= len(p) {
			return g, fmt.Errorf("correction framing")
		}
		last += int(n)
		if last >= len(g.masks) || p[k] == 0 {
			return g, fmt.Errorf("correction index")
		}
		g.masks[last] ^= p[k]
		p = p[k+1:]
	}
	return g, nil
}
func buildRecipe2212(plain, raw []byte, st *repDFStream) ([]byte, int, int, int, error) {
	windows, e := windows2212(st, 0, len(plain))
	if e != nil {
		return nil, 0, 0, 0, e
	}
	sk := &repIRSkeleton{Codec: repIRPred, Profile: 0, TailPadBits: st.TailPadBits, TailPadLen: st.TailPadLen, StreamLen: len(raw), CRC: crc32.ChecksumIEEE(raw)}
	for _, b := range st.Blocks {
		m := repIRBlockMeta{Final: b.Final, Kind: b.Kind, PadBits: b.PadBits, PadLen: b.PadLen, StoredLen: b.PlainLen, HLIT: b.HLIT, HDIST: b.HDIST, HCLEN: b.HCLEN, CLLens: b.CLLens, CLSyms: b.CLSyms, NTokens: len(b.Tokens)}
		sk.Blocks = append(sk.Blocks, m)
	}
	m := &f27FastEncL6{f27FastGen: f27FastGen{cur: f27MaxStoreBlockSize}}
	var tok f27Tokens
	var modes []byte
	pred, fallback, correctionBytes := 0, 0, 0
	for i := 0; i < len(plain); i += f27MaxStoreBlockSize {
		in := plain[i:min(len(plain), i+f27MaxStoreBlockSize)]
		w := windows[i/f27MaxStoreBlockSize]
		actual, e := captureFrozen2212(m)
		if e != nil {
			return nil, 0, 0, 0, e
		}
		tok.reset()
		if len(in) >= 128 {
			m.encode(&tok, in)
		}
		if w.stored {
			modes = append(modes, 0)
			continue
		}
		sk.Units = append(sk.Units, repIRUnitIdx{PlainLen: len(in), NTokens: len(w.tokens)})
		allLit := true
		for _, v := range w.tokens {
			if !v.IsLiteral() {
				allLit = false
				break
			}
		}
		if allLit {
			modes = append(modes, 1)
			continue
		}
		var cand []repDFToken
		for _, v := range tok.tokens[:tok.n] {
			q, e := nativeToken2212(v)
			if e != nil {
				return nil, 0, 0, 0, e
			}
			cand = append(cand, q)
		}
		if slices.Equal(cand, w.tokens) {
			g, e := prime2212(plain, i)
			if e != nil {
				return nil, 0, 0, 0, e
			}
			diff, e := correction2212(actual, g)
			if e != nil {
				return nil, 0, 0, 0, e
			}
			modes = append(modes, 2)
			modes = binary.AppendUvarint(modes, uint64(len(diff)))
			modes = append(modes, diff...)
			pred++
			correctionBytes += len(diff)
		} else {
			modes = append(modes, 3)
			modes = binary.AppendUvarint(modes, uint64(len(w.tokens)))
			for _, v := range w.tokens {
				modes = binary.AppendUvarint(modes, uint64(v))
			}
			fallback++
		}
	}
	meta := sk.Marshal()
	out := append([]byte("F27R1"), binary.AppendUvarint(nil, uint64(len(meta)))...)
	out = append(out, meta...)
	out = append(out, modes...)
	return out, pred, fallback, correctionBytes, nil
}
func decodeRecipe2212(plain, recipe []byte) ([]byte, error) {
	if !bytes.HasPrefix(recipe, []byte("F27R1")) {
		return nil, fmt.Errorf("recipe marker")
	}
	p := recipe[5:]
	uv := func() (uint64, error) {
		n, k := binary.Uvarint(p)
		if k <= 0 {
			return 0, fmt.Errorf("recipe integer")
		}
		p = p[k:]
		return n, nil
	}
	n, e := uv()
	if e != nil || n > uint64(len(p)) {
		return nil, fmt.Errorf("skeleton span")
	}
	sk, e := repIRParseSkeleton(p[:n], len(plain))
	if e != nil {
		return nil, e
	}
	p = p[n:]
	var flat []repDFToken
	units := 0
	var tok f27Tokens
	for i := 0; i < len(plain); i += f27MaxStoreBlockSize {
		if len(p) == 0 {
			return nil, fmt.Errorf("missing mode")
		}
		mode := p[0]
		p = p[1:]
		in := plain[i:min(len(plain), i+f27MaxStoreBlockSize)]
		if mode == 0 {
			continue
		}
		if units >= len(sk.Units) {
			return nil, fmt.Errorf("unit count")
		}
		u := sk.Units[units]
		units++
		var tt []repDFToken
		switch mode {
		case 1:
			for _, b := range in {
				tt = append(tt, repDFLiteral(b))
			}
		case 2:
			n, e := uv()
			if e != nil || n > uint64(len(p)) {
				return nil, fmt.Errorf("correction span")
			}
			g, e := prime2212(plain, i)
			if e != nil {
				return nil, e
			}
			g, e = applyCorrection2212(g, p[:n])
			if e != nil {
				return nil, e
			}
			p = p[n:]
			f, e := restoreFrozen2212(g)
			if e != nil {
				return nil, e
			}
			tok.reset()
			f.encode(&tok, in)
			for _, v := range tok.tokens[:tok.n] {
				q, e := nativeToken2212(v)
				if e != nil {
					return nil, e
				}
				tt = append(tt, q)
			}
		case 3:
			n, e := uv()
			if e != nil || n > uint64(len(in)) {
				return nil, fmt.Errorf("token fallback count")
			}
			for j := uint64(0); j < n; j++ {
				q, e := uv()
				if e != nil || q > 1<<32-1 {
					return nil, fmt.Errorf("token fallback")
				}
				tt = append(tt, repDFToken(q))
			}
		default:
			return nil, fmt.Errorf("unknown mode")
		}
		if len(tt) != u.NTokens || len(in) != u.PlainLen {
			return nil, fmt.Errorf("unit geometry")
		}
		sum := 0
		for _, t := range tt {
			sum += repIRtokenPlain(t)
		}
		if sum != len(in) {
			return nil, fmt.Errorf("unit coverage")
		}
		flat = append(flat, tt...)
	}
	if len(p) != 0 || units != len(sk.Units) {
		return nil, fmt.Errorf("recipe trailing")
	}
	st := &repDFStream{Plain: plain, TailPadBits: sk.TailPadBits, TailPadLen: sk.TailPadLen}
	off, ti := 0, 0
	for _, m := range sk.Blocks {
		b := repDFBlock{Final: m.Final, Kind: m.Kind, PlainOff: off, PadBits: m.PadBits, PadLen: m.PadLen, HLIT: m.HLIT, HDIST: m.HDIST, HCLEN: m.HCLEN, CLLens: m.CLLens, CLSyms: m.CLSyms}
		if m.Kind == repDFStored {
			b.PlainLen = m.StoredLen
		} else {
			if m.NTokens > len(flat)-ti {
				return nil, fmt.Errorf("tokens short")
			}
			b.Tokens = flat[ti : ti+m.NTokens]
			ti += m.NTokens
			for _, v := range b.Tokens {
				b.PlainLen += repIRtokenPlain(v)
			}
			if m.Kind == repDFDynamic {
				b.LitLens, b.DistLens = repIRExpandLengths(&m)
			}
		}
		off += b.PlainLen
		st.Blocks = append(st.Blocks, b)
	}
	if off != len(plain) || ti != len(flat) {
		return nil, fmt.Errorf("whole logical coverage")
	}
	var out bytes.Buffer
	if e := st.Replay(&out); e != nil {
		return nil, e
	}
	if out.Len() != sk.StreamLen || crc32.ChecksumIEEE(out.Bytes()) != sk.CRC {
		return nil, fmt.Errorf("whole compressed receipt")
	}
	return out.Bytes(), nil
}

type stockSink2212 struct {
	h                        hash.Hash
	n, meta, external, units int
}

func (s *stockSink2212) Plain(p []byte) error { s.h.Write(p); s.n += len(p); return nil }
func (s *stockSink2212) Unit(i int, p []byte) error {
	if i != s.units {
		return fmt.Errorf("unit order")
	}
	s.units++
	s.meta += len(binary.AppendUvarint(nil, uint64(len(p))))
	if len(p) < gzUnitInline {
		s.meta += len(p)
	} else {
		s.meta += 32
		s.external += len(p)
	}
	return nil
}
func TestBacklogGo127ExactExperimentalRecipe2212(t *testing.T) {
	if runtime.Version() != "go1.27.0" {
		t.Fatal(runtime.Version())
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5", "/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz"} {
		t.Run(filepath.Base(p), func(t *testing.T) {
			b, e := os.ReadFile(p)
			must(e)
			b = b[:min(len(b), 2<<20)]
			raw, e := deflateGo1272212(b, nil, 6, len(b))
			must(e)
			st, e := parseGo1272212(raw, nil)
			must(e)
			if !bytes.Equal(st.Plain, b) {
				t.Fatal("original decode")
			}
			t0 := time.Now()
			recipe, pred, fb, cor, e := buildRecipe2212(b, raw, st)
			must(e)
			encWall := time.Since(t0)
			t0 = time.Now()
			out, e := decodeRecipe2212(b, recipe)
			must(e)
			if !bytes.Equal(out, raw) {
				t.Fatal("complete frozen serialized recipe wire")
			}
			decWall := time.Since(t0)
			sink := &stockSink2212{h: sha256.New()}
			t0 = time.Now()
			ss, _, e := repIREncodeStream(bytes.NewReader(raw), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Mode: "balanced", RestartHeaders: true, Exact: true, Workers: 1}, sink)
			must(e)
			stockWall := time.Since(t0)
			want := sha256.Sum256(b)
			if !bytes.Equal(sink.h.Sum(nil), want[:]) || sink.n != len(b) || ss.StreamLen != int64(len(raw)) {
				t.Fatal("stock description source")
			}
			table := len(binary.AppendUvarint(nil, uint64(len(ss.Skeleton)))) + len(ss.Skeleton) + len(binary.AppendUvarint(nil, uint64(ss.Units))) + sink.meta
			t.Logf("actual source=%s bytes=%d raw=%d raw_sha=%x stock_table=%d stock_external_units=%d stock_seek_index=%d stock_recipe_without_index=%d stock_recipe_with_index=%d stock_wall=%v frozen_recipe_no_wire_index=%d pred_windows=%d explicit_fallback=%d sparse_correction=%d frozen_encode=%v frozen_decode=%v", p, len(b), len(raw), sha256.Sum256(raw), table, sink.external, len(ss.RangeIndexData), table+sink.external, table+sink.external+len(ss.RangeIndexData), stockWall, len(recipe), pred, fb, cor, encWall, decWall)
		})
	}
}
