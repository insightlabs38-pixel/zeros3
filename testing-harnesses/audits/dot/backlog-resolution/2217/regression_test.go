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
	"sort"
	"testing"
	"time"
)

func deflateGo1272217(p, dict []byte, level, writeChunk int) ([]byte, error) {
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
func parseGo1272217(raw, dict []byte) (*repDFStream, error) {
	repDFinitFixed()
	s := &repDFStream{Plain: bytes.Clone(dict)}
	p := repDFparser{br: repDFbitReader{data: raw}, opt: repDFOptions{}.norm(), s: s}
	e := p.run()
	return s, e
}

// The Huffman writer may combine multiple compressor windows under one DEFLATE
// block header. Slice decoded token decisions by actual 65535-byte compressor
// position, not by bitstream block header.
type goWindow2217 struct {
	tokens []repDFToken
	stored bool
	n      int
}

func windows2217(st *repDFStream, prefix, rawLen int) (map[int]goWindow2217, error) {
	const block = 65535
	out := map[int]goWindow2217{}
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
func nativeToken2217(t f27Token) (repDFToken, error) {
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
type snap2217 struct {
	tail  []byte
	masks []byte
}

func captureFrozen2217(e *f27FastEncL6) (snap2217, error) {
	start := max(len(e.hist)-f27MaxMatchOffset, 0)
	tail := e.hist[start:]
	w := (len(tail) + 7) / 8
	x := snap2217{bytes.Clone(tail), make([]byte, w*3)}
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
func restoreFrozen2217(x snap2217) (*f27FastEncL6, error) {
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
func prime2217(b []byte, i int) (snap2217, error) {
	f := &f27FastEncL6{f27FastGen: f27FastGen{cur: f27MaxStoreBlockSize}}
	var tok f27Tokens
	for j := max(0, i-2*f27MaxStoreBlockSize); j < i; j += f27MaxStoreBlockSize {
		tok.reset()
		f.encode(&tok, b[j:j+f27MaxStoreBlockSize])
	}
	return captureFrozen2217(f)
}
func correction2217(a, g snap2217) ([]byte, error) {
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
func applyCorrection2217(g snap2217, p []byte) (snap2217, error) {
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
func buildRecipe2217(plain, raw []byte, st *repDFStream) ([]byte, int, int, int, error) {
	windows, e := windows2217(st, 0, len(plain))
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
		actual, e := captureFrozen2217(m)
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
			q, e := nativeToken2217(v)
			if e != nil {
				return nil, 0, 0, 0, e
			}
			cand = append(cand, q)
		}
		if slices.Equal(cand, w.tokens) {
			g, e := prime2217(plain, i)
			if e != nil {
				return nil, 0, 0, 0, e
			}
			diff, e := correction2217(actual, g)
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
func decodeRecipe2217(plain, recipe []byte) ([]byte, error) {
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
			g, e := prime2217(plain, i)
			if e != nil {
				return nil, e
			}
			g, e = applyCorrection2217(g, p[:n])
			if e != nil {
				return nil, e
			}
			p = p[n:]
			f, e := restoreFrozen2217(g)
			if e != nil {
				return nil, e
			}
			tok.reset()
			f.encode(&tok, in)
			for _, v := range tok.tokens[:tok.n] {
				q, e := nativeToken2217(v)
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

type stockSink2217 struct {
	h                        hash.Hash
	n, meta, external, units int
}

func (s *stockSink2217) Plain(p []byte) error { s.h.Write(p); s.n += len(p); return nil }
func (s *stockSink2217) Unit(i int, p []byte) error {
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
func frozenMaterializeRange2217(skel []byte, ix *repIRRangeIndex, step int, unit func(i int) ([]byte, error),
	plainAt func(from, to int64) ([]byte, error), a, b int64) ([]byte, repIRRangeNeeds, error) {
	var need repIRRangeNeeds
	need.SkeletonBytes = len(skel)
	sk, err := repIRParseSkeleton(skel, 1<<40)
	if err != nil {
		return nil, need, err
	}
	if sk.Codec != repIRPred {
		return nil, need, repIRcorrupt("range materialization supports the predictive codec only")
	}
	if a < 0 || b < a || b > int64(sk.StreamLen) {
		return nil, need, fmt.Errorf("range [%d,%d) outside the %d byte stream", a, b, sk.StreamLen)
	}
	nu := len(sk.Units)
	startPos := make([]int64, nu) // plaintext offset of each unit
	tokStart := make([]int, nu)   // global token index of each unit's first token
	storedPos := map[int]int64{}  // plaintext offset of each stored block
	blockTok := make([]int, len(sk.Blocks)+1)
	{
		for i := range sk.Blocks {
			blockTok[i+1] = blockTok[i] + sk.Blocks[i].NTokens
		}
		var acc int64
		next := 0 // next block to examine for stored placement
		ti := 0
		place := func(limit int) {
			for next < len(sk.Blocks) && blockTok[next] <= limit {
				if sk.Blocks[next].Kind == repDFStored {
					storedPos[next] = acc
					acc += int64(sk.Blocks[next].StoredLen)
				}
				next++
			}
		}
		for k, u := range sk.Units {
			place(ti)
			startPos[k], tokStart[k] = acc, ti
			acc += int64(u.PlainLen)
			ti += u.NTokens
		}
		place(1 << 60)
	}
	// starting unit: the last indexed unit whose first byte lies before a
	u0 := -1
	if a > 0 {
		if j := sort.Search(len(ix.UnitBits), func(i int) bool { return ix.UnitBits[i]/8 >= a }) - 1; j >= 0 {
			u0 = j * step
		}
	}
	var startBit int64
	g := 0 // global token index decoding starts at
	if u0 >= 0 {
		startBit, g = ix.UnitBits[u0/step], tokStart[u0]
		need.FirstUnit = u0
	}
	// block containing token g
	bi := 0
	for u0 >= 0 && bi < len(sk.Blocks) && (sk.Blocks[bi].Kind == repDFStored || blockTok[bi+1] <= g) {
		bi++
	}
	if u0 >= 0 && bi == len(sk.Blocks) {
		return nil, need, repIRcorrupt("unit %d starts after the last block", u0)
	}
	bi0 := bi

	// unit token cache (small LRU)
	type cached struct {
		k    int
		toks []repDFToken
	}
	var cache []cached
	var fetched [][2]int64
	tokensOf := func(k int) ([]repDFToken, error) {
		for _, c := range cache {
			if c.k == k {
				return c.toks, nil
			}
		}
		u := sk.Units[k]
		wbase := max(0, startPos[k]-repIRwarmMax)
		pl, err := plainAt(wbase, startPos[k]+int64(u.PlainLen))
		if err != nil {
			return nil, err
		}
		if int64(len(pl)) != startPos[k]+int64(u.PlainLen)-wbase {
			return nil, repIRcorrupt("plaintext fetch returned %d bytes", len(pl))
		}
		fetched = append(fetched, [2]int64{wbase, wbase + int64(len(pl))})
		data, err := unit(k)
		if err != nil {
			return nil, err
		}
		need.UnitBytes += len(data)
		need.UnitsDecoded++
		toks, err := decodeFrozenUnit2217(data, pl, int(startPos[k]-wbase), u.PlainLen)
		if err != nil {
			return nil, err
		}
		if len(toks) != u.NTokens {
			return nil, repIRcorrupt("unit %d decodes to %d tokens, index says %d", k, len(toks), u.NTokens)
		}
		cache = append(cache, cached{k, toks})
		if len(cache) > 128 {
			cache = cache[1:]
		}
		return toks, nil
	}
	unitOf := func(tok int) int { return sort.Search(nu, func(i int) bool { return tokStart[i] > tok }) - 1 }
	tokenAt := func(tok int) (repDFToken, error) {
		k := unitOf(tok)
		if k < 0 || k >= nu {
			return 0, repIRcorrupt("token %d has no unit", tok)
		}
		ts, err := tokensOf(k)
		if err != nil {
			return 0, err
		}
		return ts[tok-tokStart[k]], nil
	}

	emitted := map[int]bool{}
	var out bytes.Buffer
	w := repDFNewStreamWriterAt(&out, startBit)
	done := func() bool { return w.BitPos() >= 8*b }
	for ; bi < len(sk.Blocks) && !done(); bi++ {
		m := &sk.Blocks[bi]
		blk := repDFBlock{Final: m.Final, Kind: m.Kind}
		if m.Kind == repDFStored {
			blk.PadBits, blk.PadLen, blk.PlainLen, blk.AutoPad = m.PadBits, m.PadLen, m.StoredLen, m.AutoPad
			from := storedPos[bi]
			data, err := plainAt(from, from+int64(m.StoredLen))
			if err != nil {
				return nil, need, err
			}
			fetched = append(fetched, [2]int64{from, from + int64(len(data))})
			if err := w.Begin(&blk); err != nil {
				return nil, need, err
			}
			if err := w.Stored(&blk, data); err != nil {
				return nil, need, err
			}
			continue
		}
		if m.Kind == repDFDynamic && !m.Pred {
			blk.HLIT, blk.HDIST, blk.HCLEN, blk.CLLens, blk.CLSyms = m.HLIT, m.HDIST, m.HCLEN, m.CLLens, m.CLSyms
			if blk.LitLens, blk.DistLens = repIRExpandLengths(m); blk.LitLens == nil {
				return nil, need, repIRcorrupt("block %d code lengths", bi)
			}
		}
		if m.Pred { // every token of the block is needed before its header is known
			toks := make([]repDFToken, 0, m.NTokens)
			for t := blockTok[bi]; t < blockTok[bi+1]; t++ {
				tk, err := tokenAt(t)
				if err != nil {
					return nil, need, err
				}
				toks = append(toks, tk)
			}
			plainLen := 0
			for _, tk := range toks {
				plainLen += repIRtokenPlain(tk)
			}
			kind, pm, ok := repIRpredictBlock(m.PredBy, toks, plainLen)
			if !ok || kind != repDFDynamic {
				return nil, need, repIRcorrupt("block %d: predicted header is not dynamic", bi)
			}
			blk.HLIT, blk.HDIST, blk.HCLEN, blk.CLLens, blk.CLSyms = pm.HLIT, pm.HDIST, pm.HCLEN, pm.CLLens, pm.CLSyms
			if blk.LitLens, blk.DistLens = repIRExpandLengths(&pm); blk.LitLens == nil {
				return nil, need, repIRcorrupt("block %d: predicted code lengths", bi)
			}
		}
		first := blockTok[bi]
		if u0 >= 0 && bi == bi0 {
			// the range starts inside this block: its header lies before startBit
			first = g
			if err := w.Resume(&blk); err != nil {
				return nil, need, err
			}
		} else if err := w.Begin(&blk); err != nil {
			return nil, need, err
		}
		for t := first; t < blockTok[bi+1]; t++ {
			emitted[unitOf(t)] = true
			tk, err := tokenAt(t)
			if err != nil {
				return nil, need, err
			}
			if err := w.Token(tk); err != nil {
				return nil, need, err
			}
			if done() {
				break
			}
		}
		if done() {
			break
		}
		if err := w.End(); err != nil {
			return nil, need, err
		}
	}
	if bi >= len(sk.Blocks) && !done() {
		if err := w.Finish(sk.TailPadBits, sk.TailPadLen); err != nil {
			return nil, need, err
		}
	}
	if err := w.Drain(); err != nil {
		return nil, need, err
	}
	need.OutBytes = out.Len()
	need.RangeUnits = len(emitted)
	need.HeaderUnits = need.UnitsDecoded - need.RangeUnits
	sort.Slice(fetched, func(i, j int) bool { return fetched[i][0] < fetched[j][0] })
	hi := int64(-1)
	for _, iv := range fetched { // union of the fetched intervals
		if iv[1] <= hi {
			continue
		}
		need.PlainBytes += iv[1] - max(iv[0], hi)
		hi = iv[1]
	}
	base := startBit / 8
	if b > base+int64(out.Len()) {
		return nil, need, repIRcorrupt("range ends at %d but only %d bytes were produced from %d", b, base+int64(out.Len()), base)
	}
	return append([]byte(nil), out.Bytes()[a-base:b-base]...), need, nil
}

func decodeFrozenUnit2217(data, pl []byte, start, n int) ([]repDFToken, error) {
	if len(data) == 0 || start < 0 || start+n > len(pl) {
		return nil, fmt.Errorf("frozen unit geometry")
	}
	mode := data[0]
	p := data[1:]
	in := pl[start : start+n]
	var out []repDFToken
	uv := func() (uint64, error) {
		v, k := binary.Uvarint(p)
		if k <= 0 {
			return 0, fmt.Errorf("recipe varint")
		}
		p = p[k:]
		return v, nil
	}
	switch mode {
	case 1:
		for _, b := range in {
			out = append(out, repDFLiteral(b))
		}
	case 2:
		x, e := uv()
		if e != nil || x > uint64(len(p)) {
			return nil, fmt.Errorf("correction length")
		}
		g, e := prime2217(pl, start)
		if e != nil {
			return nil, e
		}
		g, e = applyCorrection2217(g, p[:x])
		if e != nil {
			return nil, e
		}
		p = p[x:]
		f, e := restoreFrozen2217(g)
		if e != nil {
			return nil, e
		}
		var t f27Tokens
		f.encode(&t, in)
		for _, v := range t.tokens[:t.n] {
			q, e := nativeToken2217(v)
			if e != nil {
				return nil, e
			}
			out = append(out, q)
		}
	case 3:
		x, e := uv()
		if e != nil || x > uint64(n) {
			return nil, fmt.Errorf("explicit count")
		}
		for j := uint64(0); j < x; j++ {
			q, e := uv()
			if e != nil || q > 1<<32-1 {
				return nil, fmt.Errorf("explicit token")
			}
			out = append(out, repDFToken(q))
		}
	default:
		return nil, fmt.Errorf("unknown frozen unit")
	}
	if len(p) != 0 {
		return nil, fmt.Errorf("frozen unit trailing")
	}
	sum := 0
	for _, t := range out {
		sum += repIRtokenPlain(t)
	}
	if sum != n {
		return nil, fmt.Errorf("frozen unit cover")
	}
	return out, nil
}
func splitRecipe2217(recipe []byte, logical int) ([]byte, [][]byte, error) {
	if !bytes.HasPrefix(recipe, []byte("F27R1")) {
		return nil, nil, fmt.Errorf("recipe")
	}
	p := recipe[5:]
	n, k := binary.Uvarint(p)
	if k <= 0 || n > uint64(len(p)-k) {
		return nil, nil, fmt.Errorf("skeleton")
	}
	p = p[k:]
	sk := p[:n]
	p = p[n:]
	var units [][]byte
	for off := 0; off < logical; off += f27MaxStoreBlockSize {
		if len(p) == 0 {
			return nil, nil, fmt.Errorf("missing mode")
		}
		old := p
		mode := p[0]
		p = p[1:]
		switch mode {
		case 0:
			continue
		case 1:
		case 2:
			x, j := binary.Uvarint(p)
			if j <= 0 || x > uint64(len(p)-j) {
				return nil, nil, fmt.Errorf("correction")
			}
			p = p[j+int(x):]
		case 3:
			x, j := binary.Uvarint(p)
			if j <= 0 || x > uint64(logical) {
				return nil, nil, fmt.Errorf("explicit count")
			}
			p = p[j:]
			for i := uint64(0); i < x; i++ {
				_, j = binary.Uvarint(p)
				if j <= 0 {
					return nil, nil, fmt.Errorf("explicit token")
				}
				p = p[j:]
			}
		default:
			return nil, nil, fmt.Errorf("unknown mode")
		}
		units = append(units, old[:len(old)-len(p)])
	}
	if len(p) != 0 {
		return nil, nil, fmt.Errorf("trailing modes")
	}
	return sk, units, nil
}
func index2217(st *repDFStream) *repIRRangeIndex {
	out := &repIRRangeIndex{}
	for _, b := range st.Blocks {
		if b.Kind == repDFStored {
			continue
		}
		lit, dist := b.LitLens, b.DistLens
		if b.Kind == repDFFixed {
			lit, dist = repDFfixedLitL, repDFfixedDstL
		}
		pos := b.PlainOff
		bit := b.StartBit + 3 + int64(b.HeaderBits)
		for _, t := range b.Tokens {
			if pos%f27MaxStoreBlockSize == 0 {
				out.UnitBits = append(out.UnitBits, bit)
			}
			bit += int64(lit[t.Sym()])
			if !t.IsLiteral() {
				bit += int64(repDFlenExtra[t.Sym()-257]) + int64(dist[t.DistCode()]) + int64(repDFdistExtr[t.DistCode()])
			}
			pos += repIRtokenPlain(t)
		}
	}
	return out
}

type rangeStock2217 struct {
	stockSink2217
	us [][]byte
}

func (s *rangeStock2217) Unit(i int, p []byte) error {
	if e := s.stockSink2217.Unit(i, p); e != nil {
		return e
	}
	s.us = append(s.us, bytes.Clone(p))
	return nil
}
func TestBacklogGo127FrozenSeek2217(t *testing.T) {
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
			raw, e := deflateGo1272217(b, nil, 6, len(b))
			must(e)
			st, e := parseGo1272217(raw, nil)
			must(e)
			recipe, pr, fb, _, e := buildRecipe2217(b, raw, st)
			must(e)
			full, e := decodeRecipe2217(b, recipe)
			must(e)
			if !bytes.Equal(full, raw) {
				t.Fatal("full frozen")
			}
			sk, units, e := splitRecipe2217(recipe, len(b))
			must(e)
			idx := index2217(st)
			if len(idx.UnitBits) != len(units) {
				t.Fatal("frozen seek unit count", len(idx.UnitBits), len(units))
			}
			indexBytes := idx.Marshal()
			idx, e = repIRParseRangeIndex(indexBytes, len(units))
			must(e)
			stock := &rangeStock2217{stockSink2217: stockSink2217{h: sha256.New()}}
			ss, _, e := repIREncodeStream(bytes.NewReader(raw), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Mode: "balanced", RestartHeaders: true, Exact: true, Workers: 1}, stock)
			must(e)
			normalIndex, e := ss.Index()
			must(e)
			plainAt := func(a, z int64) ([]byte, error) {
				if a < 0 || z < a || z > int64(len(b)) {
					return nil, fmt.Errorf("plain fetch range")
				}
				return b[a:z], nil
			}
			type totals struct {
				plain, out               int64
				header, unitBytes, units int
				elapsed                  time.Duration
			}
			aa, bb := totals{}, totals{}
			for j := 0; j < 12; j++ {
				lo := int64(j) * int64(max(len(raw)-4096, 0)) / 11
				hi := min(int64(len(raw)), lo+4096)
				for arm := 0; arm < 2; arm++ {
					var got []byte
					var n repIRRangeNeeds
					start := time.Now()
					if arm == 0 {
						got, n, e = repIRMaterializeRange(ss.Skeleton, normalIndex, 1, func(i int) ([]byte, error) { return stock.us[i], nil }, plainAt, lo, hi)
					} else {
						got, n, e = frozenMaterializeRange2217(sk, idx, 1, func(i int) ([]byte, error) { return units[i], nil }, plainAt, lo, hi)
					}
					must(e)
					if !bytes.Equal(got, raw[lo:hi]) {
						t.Fatal("actual compressed range bytes", arm, lo, hi)
					}
					t0 := &aa
					if arm == 1 {
						t0 = &bb
					}
					t0.plain += n.PlainBytes
					t0.out += int64(n.OutBytes)
					t0.header += n.HeaderUnits
					t0.unitBytes += n.UnitBytes
					t0.units += n.UnitsDecoded
					t0.elapsed += time.Since(start)
				}
			}
			t.Logf("actual seek source=%s plain=%d raw=%d frozen_pred=%d fallback=%d frozen_recipe=%d index=%d stock_recipe_units=%d index=%d 12 exact selected 4KiB stock plain/out/units/header/recipe/wall=%d/%d/%d/%d/%d/%v frozen=%d/%d/%d/%d/%d/%v", p, len(b), len(raw), pr, fb, len(recipe), len(indexBytes), ss.UnitBytes, len(ss.RangeIndexData), aa.plain, aa.out, aa.units, aa.header, aa.unitBytes, aa.elapsed, bb.plain, bb.out, bb.units, bb.header, bb.unitBytes, bb.elapsed)
		})
	}
}
