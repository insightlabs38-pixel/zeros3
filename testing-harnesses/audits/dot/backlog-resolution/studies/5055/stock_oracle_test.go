package main

import (
	"encoding/binary"
	"math/bits"
)

func pqFlatChunkStock5055(c *pqFlat, keep func(row int) bool, md *tcFields) ([]byte, *tcFields, error) {
	var out []byte
	bw := bits.Len(uint(c.spec.MaxDef))
	var defs []uint8
	var vals []byte
	rows, plain, at := 0, int64(0), 0
	flush := func() {
		if rows == 0 {
			return
		}
		var body []byte
		if c.spec.MaxDef > 0 {
			var lv []byte
			for i := 0; i < len(defs); {
				j := i
				for j < len(defs) && defs[j] == defs[i] {
					j++
				}
				lv = binary.AppendUvarint(lv, uint64(j-i)<<1)
				for k := 0; k < (bw+7)/8; k++ {
					lv = append(lv, byte(uint(defs[i])>>(8*k)))
				}
				i = j
			}
			body = append(binary.LittleEndian.AppendUint32(body, uint32(len(lv))), lv...)
		}
		body = append(body, vals...)
		h := &tcFields{}
		dh := &tcFields{}
		dh.set(1, tcI32, int64(rows))
		dh.set(2, tcI32, int64(repPQEncPlain))
		dh.set(3, tcI32, int64(repPQEncRLE))
		dh.set(4, tcI32, int64(repPQEncRLE))
		h.set(1, tcI32, int64(repPQPageData))
		h.set(2, tcI32, int64(len(body)))
		h.set(3, tcI32, int64(len(body)))
		h.set(5, tcStruct, dh)
		head := tcAppendFields(nil, h)
		out = append(append(out, head...), body...)
		plain += int64(len(head) + len(body))
		rows, defs, vals = 0, defs[:0], vals[:0]
	}
	bools := 0
	for row := 0; row < c.rows; row++ {
		v := c.value(row, &at)
		if !keep(row) {
			continue
		}
		if c.spec.MaxDef > 0 {
			d := uint8(c.spec.MaxDef)
			if v == nil {
				d = c.defs[row]
			}
			defs = append(defs, d)
		}
		if v != nil {
			if c.spec.Phys == repPQTBoolean { // PLAIN booleans are bits
				if bools%8 == 0 {
					vals = append(vals, 0)
				}
				vals[len(vals)-1] |= (v[0] & 1) << (bools % 8)
				bools++
			} else {
				vals = append(vals, v...)
			}
		}
		if rows++; len(vals) >= 1<<20 && c.spec.Phys != repPQTBoolean || rows >= 1<<20 {
			flush()
			bools = 0
		}
	}
	flush()
	m := &tcFields{}
	for _, x := range *md {
		switch x.id {
		case 1, 3: // type, path in the schema
			m.set(x.id, x.t, x.v)
		}
	}
	n := int64(0)
	for row := 0; row < c.rows; row++ {
		if keep(row) {
			n++
		}
	}
	m.set(2, tcListType, &tcList{t: tcI32, items: []any{int64(repPQEncPlain), int64(repPQEncRLE)}})
	m.set(4, tcI32, int64(repPQCodecNone))
	m.set(5, tcI64, n)
	m.set(6, tcI64, plain)
	m.set(7, tcI64, int64(len(out)))
	m.set(9, tcI64, int64(0))
	return out, m, nil
}
