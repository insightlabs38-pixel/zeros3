"""Exact six-byte entries for a bounded single base; dense layout remains general."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
kind=sys.argv[3] if len(sys.argv)>3 else "interleaved"
assert kind in ("interleaved","split")
s=src.read_text()
def once(s,a,b):
    assert s.count(a)==1,(s.count(a),a)
    return s.replace(a,b,1)
a,b=s.index('func (c *authIdxCache) get('),s.index('// AuthorityMigrate admits')
x=s[a:b]
x=once(x,'dwDcoreBuildIndex([][]byte{b}, p)','dwDcoreBuildIndexLayout([][]byte{b}, p, true)')
x=once(x,'int64(len(x.table))*8 + int64(cap(b))','x.tableBytes() + int64(cap(b))')
s=s[:a]+x+s[b:]
a,b=s.index('type dwDcoreIndex struct'),s.index('// Candidate is one possible set of delta bases')
x=s[a:b]
x=once(x,'table  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty',
       'table  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty\n\tpacked []byte // exact 24-bit tag and 24-bit offset for bounded single bases')
if kind=="split":
    x=once(x,'packed []byte // exact 24-bit tag and 24-bit offset for bounded single bases',
            'packed []uint32 // low 32 bits of the exact 48-bit slot\n\ttagHi []uint16 // high 16 bits, separate from position and low tag bits')
x=once(x,'func dwDcoreBuildIndex(bases [][]byte, p dwDcoreParams) (*dwDcoreIndex, error) {',
         '''func dwDcoreBuildIndex(bases [][]byte, p dwDcoreParams) (*dwDcoreIndex, error) {
	return dwDcoreBuildIndexLayout(bases, p, false)
}

const dwDcoreShortPosMask = (1 << 24) - 1

func dwDcoreBuildIndexLayout(bases [][]byte, p dwDcoreParams, compact bool) (*dwDcoreIndex, error) {''')
alloc='''		x.packed = make([]byte, 6*(1<<tbits)+2) // pad the last six-byte little-endian load'''
if kind=="split":
    alloc='''		x.packed = make([]uint32, 1<<tbits)
		x.tagHi = make([]uint16, 1<<tbits)'''
x=once(x,'\tx.table = make([]uint64, 1<<tbits)',
         '''	if compact && len(bases) == 1 && total <= dwDcoreShortPosMask {
'''+alloc+'''
	} else {
		x.table = make([]uint64, 1<<tbits)
	}''')
data='''		at := i * 6
		v := binary.LittleEndian.Uint64(x.packed[at:])
		return (v & dwDcoreShortPosMask) | ((v >> 24) & 0xffffff)<<dwDcore_posBits'''
put='''		at := i * 6
		binary.LittleEndian.PutUint32(x.packed[at:], uint32(v))
		binary.LittleEndian.PutUint16(x.packed[at+4:], uint16(v>>32))'''
price='''	return int64(len(x.table))*8 + int64(len(x.packed))'''
if kind=="split":
    data='''		v := uint64(x.packed[i]) | uint64(x.tagHi[i])<<32
		return (v & dwDcoreShortPosMask) | (v >> 24)<<dwDcore_posBits'''
    put='''		x.packed[i] = uint32(v)
		x.tagHi[i] = uint16(v >> 32)'''
    price='''	return int64(len(x.table))*8 + int64(len(x.packed))*4 + int64(len(x.tagHi))*2'''
helper='''func (x *dwDcoreIndex) tableBytes() int64 {
'''+price+'''
}

func (x *dwDcoreIndex) slotAt(i uint64) uint64 {
	if x.packed != nil {
'''+data+'''
	}
	return x.table[i]
}

func (x *dwDcoreIndex) slotPut(i, tag, off uint64) {
	if x.packed != nil {
		v := tag<<24 | off
'''+put+'''
		return
	}
	x.table[i] = tag<<dwDcore_posBits | off
}

'''
x=once(x,'func (x *dwDcoreIndex) sampled',helper+'func (x *dwDcoreIndex) sampled')
x=once(x,'touch += x.table[m>>x.tshift]','touch += x.slotAt(m>>x.tshift)')
assert x.count('e := x.table[slot]')==2
x=x.replace('e := x.table[slot]','e := x.slotAt(slot)')
x=once(x,'x.table[slot] = tag<<dwDcore_posBits | uint64(voff+1)','x.slotPut(slot, tag, uint64(voff+1))')
x=once(x,'len(t) >= w && len(x.table) > 0','len(t) >= w && (len(x.table) > 0 || len(x.packed) > 0)')
dst.write_text(s[:a]+x+s[b:])
