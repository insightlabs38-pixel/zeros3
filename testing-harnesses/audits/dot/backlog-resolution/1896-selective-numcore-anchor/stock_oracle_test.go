package main

import (
	"context"
	"encoding/binary"
	"io"
	"math"
)

func (o *ncNumcoreObject) stockReadRange1858(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts) ([]byte, ncNumcoreDecStats, error) {
	s := ncNumcore_newSession(rv, opt.CacheBytes)
	if off < 0 || n < 0 || n > o.FileLen-off {
		return nil, s.stats(o), ncNumcoreErrRange7
	}
	out := make([]byte, n)
	end := off + n
	var gaps []byte
	gp, prev := int64(0), int64(0)
	var jobs []func() error
	fill := func(lo, hi int64, src func(a, b int64) ([]byte, error)) error { // file span [lo,hi)
		a, b := lo, hi
		if a < off {
			a = off
		}
		if b > end {
			b = end
		}
		if a >= b {
			return nil
		}
		d, err := src(a-lo, b-lo)
		if err != nil {
			return err
		}
		copy(out[a-off:], d)
		return nil
	}
	gapSrc := func(base int64) func(a, b int64) ([]byte, error) {
		return func(a, b int64) ([]byte, error) {
			if gaps == nil {
				var err error
				if gaps, err = s.gapsOf(ctx, o, 0); err != nil {
					return nil, err
				}
				s.mu.Lock()
				s.payloadRead += o.GapPLen
				s.mu.Unlock()
			}
			return gaps[base+a : base+b], nil
		}
	}
	for ti := 0; ti <= len(o.T); ti++ {
		tOff := o.FileLen
		if ti < len(o.T) {
			tOff = o.T[ti].Off
		}
		if tOff > prev {
			if err := fill(prev, tOff, gapSrc(gp)); err != nil {
				return nil, s.stats(o), err
			}
			gp += tOff - prev
		}
		if ti == len(o.T) || tOff >= end {
			break
		}
		t := &o.T[ti]
		prev = t.Off + t.Len
		if prev <= off {
			continue
		}
		wb := t.Win * int64(t.unit())
		// Only intersecting windows become decode jobs; a short final window is clipped below.
		first := max(off-t.Off, 0) / wb
		last := min(int64(len(t.W)), 1+(end-t.Off-1)/wb)
		for k := first; k < last; k++ {
			lo := t.Off + k*wb
			hi := min(lo+wb, prev)
			ti, k := ti, k
			jobs = append(jobs, func() error {
				return fill(lo, hi, func(a, b int64) ([]byte, error) {
					win, err := s.window(ctx, o, 0, ti, int64(k))
					if err != nil {
						return nil, err
					}
					return win[a:b], nil
				})
			})
		}
	}
	// Windows are independent and authenticated one by one; each writes its own span of out, so they
	// decode concurrently (bounded by opt.Workers and the process-wide token pool) and the result is
	// the same bytes in the same order as the serial loop.
	if err := ncNumcore_runJobs(ctx, jobs, opt.Workers); err != nil {
		return nil, s.stats(o), err
	}
	return out, s.stats(o), nil
}

func stockNumcoreOpen1858(r io.ReaderAt, size int64) (*ncNumcoreObject, error) {
	if size < int64(len(ncNumcore_zMagic))+ncNumcore_zTrailLen {
		return nil, ncNumcoreErrFormat7
	}
	var head [4]byte
	var tr [ncNumcore_zTrailLen]byte
	if err := ncNumcore_readFull(r, head[:], 0); err != nil {
		return nil, err
	}
	if err := ncNumcore_readFull(r, tr[:], size-ncNumcore_zTrailLen); err != nil {
		return nil, err
	}
	if string(head[:]) != ncNumcore_zMagic || string(tr[16:]) != ncNumcore_zTrailer {
		return nil, ncNumcoreErrFormat7
	}
	dirOff, dirLen := binary.LittleEndian.Uint64(tr[0:]), binary.LittleEndian.Uint64(tr[8:])
	body := uint64(size - ncNumcore_zTrailLen)
	if dirLen > ncNumcore_maxDir7 || dirOff < 4 || dirOff > body || dirLen != body-dirOff {
		return nil, ncNumcoreErrFormat7
	}
	db := make([]byte, dirLen)
	if err := ncNumcore_readFull(r, db, int64(dirOff)); err != nil {
		return nil, err
	}
	d := &ncNumcore_dr{b: db}
	o := &ncNumcoreObject{r: r, size: size, DirLen: int64(dirLen)}
	o.FileLen = d.i(math.MaxInt64 / 2)
	copy(o.FileSHA[:], d.raw(32))
	nb := d.i(ncNumcoreMaxBases7)
	for i := int64(0); i < nb && !d.bad; i++ {
		var b ncNumcoreBaseInfo
		copy(b.ID[:], d.raw(32))
		b.Len = d.i(math.MaxInt64 / 2)
		o.Bases = append(o.Bases, b)
	}
	na := d.i(ncNumcoreMaxBases7)
	for i := int64(0); i < na && !d.bad; i++ {
		var a ncNumcoreID
		copy(a[:], d.raw(32))
		o.Aux = append(o.Aux, a)
	}
	o.GapMode = uint8(d.i(1))
	o.GapSlot = uint8(d.i(ncNumcoreMaxBases7))
	o.GapLen = d.i(ncNumcoreMaxGap7)
	o.GapPLen = d.i(int64(dirOff))
	copy(o.GapSum[:], d.raw(16))
	nt := d.i(ncNumcore_maxTensor7)
	if d.bad || (o.GapMode == 1 && int(o.GapSlot) >= len(o.Bases)) || nt > int64(len(db)) {
		return nil, ncNumcoreErrFormat7
	}
	pos := int64(4) + o.GapPLen
	prev, tensorBytes := int64(0), int64(0)
	o.T = make([]ncNumcoreTDir, nt)
	for i := range o.T {
		t := &o.T[i]
		t.DT = ncNumcoreDType(d.i(255))
		t.Off = d.i(o.FileLen)
		t.Len = d.i(o.FileLen)
		t.Cols = d.i(math.MaxInt64 / 2)
		t.Win = d.i(ncNumcore_maxWinByte)
		fl := d.i(7)
		if d.bad || ncNumcore_dtNames[t.DT] == "" || t.Off < prev || t.Len > o.FileLen-t.Off {
			return nil, ncNumcoreErrFormat7
		}
		prev = t.Off + t.Len
		tensorBytes += t.Len
		if fl&1 != 0 {
			t.Ref = &ncNumcoreRef{Slot: uint8(d.i(ncNumcoreMaxBases7)), TIdx: uint32(d.i(ncNumcore_maxTensor7))}
			t.Ref.Perm = ncNumcorePermHint{Kind: uint8(d.i(1)), Heads: uint16(d.i(1 << 15))}
			if int(t.Ref.Slot) >= len(o.Bases) {
				return nil, ncNumcoreErrFormat7
			}
		}
		if fl&2 != 0 {
			pl := d.i(int64(len(db)))
			pb := d.raw(int(pl))
			if d.bad || !t.DT.IsFloat() || t.Ref == nil {
				return nil, ncNumcoreErrFormat7
			}
			p, used, err := ncNumcoreParseParams(pb, len(pb))
			if err != nil || used != len(pb) || (p.Kind != ncNumcoreKAff && p.Kind != ncNumcoreKLow) {
				return nil, ncNumcoreErrFormat7
			}
			t.P = p
		}
		if fl&4 != 0 {
			q := &ncNumcoreQParams{Arith: uint8(d.i(1))}
			q.ViaF16 = d.i(1) == 1
			q.Aux = int(d.i(int64(len(o.Aux)))) - 1
			q.Name = string(d.raw(int(d.i(ncNumcore_maxName7))))
			if _, ok := t.DT.QType(); !ok || t.Ref == nil || t.Cols <= 0 {
				return nil, ncNumcoreErrFormat7
			}
			t.Q = q
		}
		u := t.unit()
		nw, ok := ncNumcore_numWindows(t.Len, t.Win, u)
		if d.bad || !ok || t.Len%int64(u) != 0 || nw > int64(len(db)-d.p)/19 {
			return nil, ncNumcoreErrFormat7
		}
		if t.Q != nil { // windows are whole rows of whole blocks
			el, _ := ncNumcore_qBlock(ncNumcore_mustQ(t.DT))
			if t.Cols%int64(el) != 0 || t.Win%(t.Cols/int64(el)) != 0 {
				return nil, ncNumcoreErrFormat7
			}
		}
		t.pOff = pos
		t.W = make([]ncNumcoreWDir, nw)
		if nw > ncNumcorePayloadStride {
			// The bounded directory limits this index to well below MaxInt32.
			t.pRestart = int32(len(o.payloadRestarts) + 1)
		}
		for k := range t.W {
			wd := &t.W[k]
			hb := d.raw(2)
			if d.bad {
				return nil, ncNumcoreErrFormat7
			}
			wd.Mode, wd.Coder, wd.Narrow = hb[0]&7, hb[0]>>3, ncNumcoreDType(hb[1])
			wd.PLen = d.i(int64(dirOff))
			copy(wd.Sum[:], d.raw(16))
			if d.bad || wd.PLen > int64(dirOff)-pos || !wd.valid(t) {
				return nil, ncNumcoreErrFormat7
			}
			if k > 0 && k%ncNumcorePayloadStride == 0 {
				o.payloadRestarts = append(o.payloadRestarts, pos)
			}
			pos += wd.PLen
		}
	}
	if d.bad || d.p != len(db) || pos != int64(dirOff) || o.GapLen != o.FileLen-tensorBytes {
		return nil, ncNumcoreErrFormat7
	}
	return o, nil
}
