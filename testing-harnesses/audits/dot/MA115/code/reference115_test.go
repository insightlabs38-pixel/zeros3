package main

import "sort"

func secs115Reference(f *repCLFile, d []byte, hv *repCLHeapView, bodies []repCLbodyGeom, pm repCLposMap, plen int) []repIXSec {
	type cand struct {
		off, end int64
		typ      uint16
		items    []int64
	}
	var cs []cand
	for t := 0; t < repCLNumTables; t++ {
		tb := &f.Tables[t]
		if tb.Rows == 0 {
			continue
		}
		it := make([]int64, tb.Rows)
		for r := range it {
			it[r] = tb.Off + int64(r)*int64(tb.RowSize)
		}
		cs = append(cs, cand{tb.Off, tb.Off + int64(tb.Rows)*int64(tb.RowSize), uint16(0x100 + t), it})
	}
	if f.HasStr {
		var it []int64
		str := d
		for i := range str {
			if i == 0 || str[i-1] == 0 {
				it = append(it, f.Str.Off+int64(i))
			}
		}
		cs = append(cs, cand{f.Str.Off, f.Str.Off + f.Str.Size, 0x200, it})
	}
	if f.HasBlob {
		it := make([]int64, len(hv.Blobs))
		for i, e := range hv.Blobs {
			it[i] = f.Blob.Off + int64(e.Off)
		}
		cs = append(cs, cand{f.Blob.Off, f.Blob.Off + f.Blob.Size, 0x201, it})
	}
	if f.HasUS {
		it := make([]int64, len(hv.USes))
		for i, e := range hv.USes {
			it[i] = f.US.Off + int64(e.Off)
		}
		cs = append(cs, cand{f.US.Off, f.US.Off + f.US.Size, 0x202, it})
	}
	if f.HasGUID {
		var it []int64
		for o := int64(0); o < f.GUID.Size; o += 16 {
			it = append(it, f.GUID.Off+o)
		}
		cs = append(cs, cand{f.GUID.Off, f.GUID.Off + f.GUID.Size, 0x203, it})
	}
	if len(bodies) > 0 {
		var it []int64
		lo, hi := int64(1<<62), int64(0)
		for _, b := range bodies {
			if b.Opaque && b.End == 0 {
				continue
			}
			it = append(it, b.Off)
			lo = min(lo, b.Off)
			hi = max(hi, b.End)
		}
		repCLsortInt64(it)
		if len(it) > 0 {
			cs = append(cs, cand{lo, hi, 0x204, it})
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].off < cs[j].off })
	var out []repIXSec
	cur := int64(0)
	add := func(a, b int64, typ uint16, items []int64) {
		pa, pb := pm.payload(a), pm.payload(b)
		if pb <= pa {
			return
		}
		s := repIXSec{Type: typ, Off: pa, End: pb}
		for _, x := range items {
			s.Items = append(s.Items, pm.payload(x))
		}
		out = append(out, s)
	}
	for _, s := range cs {
		if s.off < cur { // overlapping region: keep the earlier section
			continue
		}
		add(cur, s.off, 0, nil)
		add(s.off, s.end, s.typ, s.items)
		cur = s.end
	}
	add(cur, int64(f.Size), 0, nil)
	if len(out) > 0 && out[len(out)-1].End != plen {
		out[len(out)-1].End = plen
	}
	return out
}

func pred115Reference(f *repCLFile, d *repCLclrSource, prevEnd int64) (uint32, error) {
	p := prevEnd
	for k := 0; k < 4 && p < d.size; k++ {
		b := d.span(p, 1)
		if d.err != nil {
			return 0, d.err
		}
		if b[0] != 0 {
			break
		}
		p++
	}
	return repCLoffToRVA(f, p), nil
}

func (c *repCLCtx) entry115Reference(i int) repIXIdentity {
	if c.blobDone[i] == 2 {
		return c.blobID[i]
	}
	e := c.Blobs[i]
	b := c.blob[e.DataOff : e.DataOff+e.Len]
	if !c.chargeIdentity(len(b)) {
		return repIXIdentity{}
	}
	m := c.Marks[i]
	if m == repCLBlobOpaque {
		c.blobID[i] = repIXHash(repCLtagBlob, b)
		c.blobDone[i] = 2
		return c.blobID[i]
	}
	if !c.sigReady {
		c.fail("signature identity before the signature references are resolved")
		return repIXIdentity{}
	}
	sl, ok := repCLParseSig(m, b, false)
	if !ok {
		c.fail("marked blob %d does not parse", i)
		return repIXIdentity{}
	}
	if !c.chargeIdentity(32 * len(sl)) {
		return repIXIdentity{}
	}
	var n []byte
	p := 0
	for _, s := range sl {
		n = append(n, b[p:s.Off]...)
		t, r, ok := repCLRowOf(repCLSetEmbType, s.Val)
		if !ok || t < 0 {
			c.fail("embedded reference %#x", s.Val)
			return repIXIdentity{}
		}
		id := c.id(t, r)
		n = append(n, id[:]...)
		p = s.Off + s.Width
	}
	n = append(n, b[p:]...)
	c.blobID[i] = repIXHash(repCLtagSig, []byte{m}, n)
	c.blobDone[i] = 2
	return c.blobID[i]
}
