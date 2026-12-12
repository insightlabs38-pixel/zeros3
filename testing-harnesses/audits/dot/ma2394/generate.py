from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(old,new):
    global s
    assert s.count(old)==1,(old,s.count(old));s=s.replace(old,new)
rep('return 8 << tbits\n}\n\n// DefaultWParams', '''return dwDcoreWSlotBytes(size)<<tbits + dwDcoreWSlotPad(size)
}

var ma2394Packed bool // true before an experimental pass starts; never changed mid-pass

func dwDcoreWSlotBytes(size int64) int64 {
    if !ma2394Packed { return 8 }
    if size <= 1<<24 { return 6 }
    if size <= 1<<32 { return 7 }
    return 8
}

func dwDcoreWSlotPad(size int64) int64 {
    n := dwDcoreWSlotBytes(size)
    return 8 - n
}

// DefaultWParams''')
a=s.index('type dwDcoreWIndex struct')
b=s.index('// pageView',a)
v=s[a:b]
v=v.replace('table  []uint64','table  []uint64\n packed []byte\n width uint64')
assert v.count('x.table = make([]uint64, 1<<tbits)')==1
v=v.replace('x.table = make([]uint64, 1<<tbits)','''x.width = uint64(dwDcoreWSlotBytes(size))
    if x.width == 8 {
        x.table = make([]uint64, 1<<tbits)
    } else {
        x.packed = make([]byte, (x.width << tbits) + 8 - x.width)
    }''')
v=v.replace('e := x.table[slot]','e := x.slot(slot)')
v=v.replace('x.table[slot] = tag<<dwDcore_posBits | uint64(off+1)','x.put(slot, tag<<dwDcore_posBits | uint64(off+1))')
v+='''func (x *dwDcoreWIndex) slot(slot uint64) uint64 {
    if x.width == 8 { return x.table[slot] }
    start := slot*x.width
    posBits := (x.width-3)*8
    u := binary.LittleEndian.Uint64(x.packed[start:start+8])
    return ((u>>posBits)&0xffffff)<<dwDcore_posBits | u & ((uint64(1)<<posBits)-1)
}

func (x *dwDcoreWIndex) put(slot, value uint64) {
    if x.width == 8 { x.table[slot]=value; return }
    start:=slot*x.width
    posBits := (x.width-3)*8
    u:=(value>>dwDcore_posBits)<<posBits | value&dwDcore_posMask
    d:=x.packed[start:start+x.width]
    binary.LittleEndian.PutUint32(d,uint32(u))
    binary.LittleEndian.PutUint16(d[4:],uint16(u>>32))
    if x.width==7 {d[6]=byte(u>>48)}
}

func (x *dwDcoreWIndex) bytesHeld() int64 {
    return int64(cap(x.table))*8+int64(cap(x.packed))
}

'''
s=s[:a]+v+s[b:]
i=s.index('func (x *dwDcoreWIndex) bestNear')
j=s.index('// WStats',i)
v=s[i:j]
assert v.count('e := x.table[slot]')==1
s=s[:i]+v.replace('e := x.table[slot]','e := x.slot(slot)')+s[j:]
rep('n = int64(len(idx.table)) * 8', 'n = idx.bytesHeld()')
p.write_text(s)
