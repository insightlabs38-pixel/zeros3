package main

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
)

var ma320Refresh, ma320Normal, ma320Repeat, ma320Distance, ma320Align int

func (e *lzrcEncoder) ma320PricesStock() {
	lenPriceTable(&e.lenPrices, &e.p.mlen)
	lenPriceTable(&e.repLenPrices, &e.p.rlen)
	for ls := range lzrcLenStates {
		for slot := uint32(0); slot < 64; slot++ {
			s := rcTreePrice(e.p.slot[ls][:], 6, slot)
			if slot >= lzrcEndPosModel {
				s += (slot>>1 - 1 - lzrcAlignBits) << 4
			}
			e.slotPrices[ls][slot] = s
		}
		for d := uint32(0); d < lzrcFullDist; d++ {
			slot := lzrcSlot(d)
			s := e.slotPrices[ls][slot]
			if slot >= 4 {
				fb := slot>>1 - 1
				base := (2 | slot&1) << fb
				s += rcReversePrice(e.p.special[base-slot:], fb, d-base)
			}
			e.distPrices[ls][d] = s
		}
	}
	for a := range uint32(1 << lzrcAlignBits) {
		e.alignPrices[a] = rcReversePrice(e.p.align[:], lzrcAlignBits, a)
	}
}

func (e *lzrcEncoder) ma320EncodeStock(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			e.ma320PricesStock()
			stale = 0
		}
		n := e.parse(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}

func (e *lzrcEncoder) ma320EncodeWitness(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			memo := &e.priceMemo320
			ma320Refresh++
			if !memo.valid || memo.mlen != e.p.mlen {
				ma320Normal++
			}
			if !memo.valid || memo.rlen != e.p.rlen {
				ma320Repeat++
			}
			if !memo.valid || memo.slot != e.p.slot || memo.special != e.p.special {
				ma320Distance++
			}
			if !memo.valid || memo.align != e.p.align {
				ma320Align++
			}
			e.updatePrices()
			m, r, s, k, a := e.lenPrices, e.repLenPrices, e.slotPrices, e.distPrices, e.alignPrices
			e.ma320PricesStock()
			if e.lenPrices != m || e.repLenPrices != r || e.slotPrices != s || e.distPrices != k || e.alignPrices != a {
				panic("snapshot price refresh diverged from complete recomputation")
			}
			stale = 0
		}
		n := e.parse(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}

func (c *packCompressor) ma320PackStock(data []byte) ([]byte, bool) {
	bs := 1 << c.blockLog
	n := (len(data) + bs - 1) / bs
	if len(data) == 0 || n > 0xffff {
		return nil, false
	}
	limit := len(data) - max(1, len(data)/16)
	tbl := packBlockHeader + n*packBlockEntry
	if tbl >= limit {
		return nil, false
	}
	// Before the first admitted block every earlier byte can only
	// be stored raw. An all-refused or already over-limit prefix
	// needs neither a matcher, a native buffer nor block hashes.
	first := 0
	for ; first < n; first++ {
		hi := min(len(data), (first+1)*bs)
		if lzrcWorthTrying(data[first*bs : hi]) {
			break
		}
		if hi > limit-tbl {
			return nil, false
		}
	}
	if first == n {
		return nil, false
	}
	if c.lz == nil {
		c.lz = newLZRCEncoder()
	}
	var dsha [32]byte
	if d := c.blk; d != nil && d.model != nil {
		dsha = d.sha
		if !c.lzSet || c.lzFor != d {
			c.lz.setDict(d.data, d.model)
			c.lzFor, c.lzSet = d, true
		}
	} else if !c.lzSet || c.lzFor != nil {
		c.lz.setDict(nil, nil)
		c.lzFor, c.lzSet = nil, true
	}
	out := slices.Grow(c.bbuf[:0], tbl+len(data))[:tbl]
	out[0], out[1] = c.blockLog, packCoderLZRC
	binary.LittleEndian.PutUint16(out[2:4], uint16(n))
	copy(out[4:36], dsha[:])
	for i := range n {
		blk := data[i*bs : min(len(data), (i+1)*bs)]
		start := len(out)
		var l uint32
		ok := false
		if i == first || i > first && lzrcWorthTrying(blk) {
			out, ok = c.lz.ma320EncodeStock(out, blk, len(blk)-1)
		}
		if ok {
			l = uint32(len(out) - start)
		} else {
			if len(blk) > limit-start {
				c.bbuf = out[:start]
				return nil, false
			}
			out = append(out[:start], blk...)
			l = uint32(len(blk)) | packBlockRaw
		}
		if len(out) > limit {
			c.bbuf = out
			return nil, false
		}
		e := out[packBlockHeader+i*packBlockEntry:]
		binary.LittleEndian.PutUint32(e, l)
		sum := sha256.Sum256(blk)
		copy(e[4:36], sum[:])
	}
	c.bbuf = out
	return out, true
}
