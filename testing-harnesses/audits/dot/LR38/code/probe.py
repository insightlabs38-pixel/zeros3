"""Ablate tag compare cost after exact interleaved six-byte slot packing."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def one(s,a,b):
    assert s.count(a)==1,(s.count(a),a)
    return s.replace(a,b,1)
a,b=s.index("func (x *dwDcoreIndex) slotAt("),s.index("// Candidate is one possible set of delta bases")
z=s[a:b]
z=one(z,'func (x *dwDcoreIndex) slotPut(','''// probeAt returns off+1 only for the full matching tag. The low 32-bit
// word includes the complete encoded position, so zero is an empty slot.
// Most nonmatching tags need no high-word access.
func (x *dwDcoreIndex) probeAt(i, tag uint64) (off uint64, used bool) {
	if x.packed != nil {
		at := i * 6
		lo := binary.LittleEndian.Uint32(x.packed[at:])
		if lo == 0 { return 0, false }
		if uint8(lo>>24) == uint8(tag) && binary.LittleEndian.Uint16(x.packed[at+4:]) == uint16(tag>>8) {
			return uint64(lo) & dwDcoreShortPosMask, true
		}
		return 0, true
	}
	e := x.table[i]
	if e == 0 { return 0, false }
	if e>>dwDcore_posBits == tag { return e & dwDcore_posMask, true }
	return 0, true
}

func (x *dwDcoreIndex) slotPut(''')
# Whole exact table access remains available for the full slot oracle. Touch
# low bits only in the packed cache's soft prefetch; the accumulator has no semantics.
z=one(z,'''	for _, m := range ms {
		touch += x.slotAt(m >> x.tshift)
	}''','''	if x.packed != nil {
		for _, m := range ms { touch += uint64(binary.LittleEndian.Uint32(x.packed[(m>>x.tshift)*6:])) }
	} else {
		for _, m := range ms { touch += x.table[m>>x.tshift] }
	}''')
assert z.count('e := x.slotAt(slot)\n\t\tif e == 0 {')==2
z=z.replace('e := x.slotAt(slot)\n\t\tif e == 0 {','tagOff, used := x.probeAt(slot, tag)\n\t\tif !used {')
z=one(z,'if e>>dwDcore_posBits == tag {\n\t\t\tn++','if tagOff != 0 {\n\t\t\tn++')
z=one(z,'if e>>dwDcore_posBits == tag {\n\t\t\tv := int64(e&dwDcore_posMask) - 1','if tagOff != 0 {\n\t\t\tv := int64(tagOff) - 1')
dst.write_text(s[:a]+z+s[b:])
