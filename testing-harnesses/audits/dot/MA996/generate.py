from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma992/source/zeros3.go').read_text()
a=s.index('func exeNormalize(');b=s.index('// restorePtrs is',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('''		reg := slices.Clone(b[r.off : r.off+r.size]) // candidates are tested on original bytes, as the decoder sees them
		out := b[r.off : r.off+r.size]
		var spans [][2]int64 // rewritten instructions, region indexes [candidate, slot end)''','''
        mode:=ma996Mode.Load()
        out:=b[r.off:r.off+r.size]
        reg:=out
        if mode&1==0{reg=slices.Clone(out)}
        slotPending:=int64(-1)
        var hashPending uint32
        var spans [][2]int64
        var rest ma996Rest
        if mode&2!=0{rest=ma996Rest{rs:make([]uint16,(r.size+exeBlock-1)/exeBlock)}}''')
edit('''				binary.LittleEndian.PutUint32(out[slot:], h)
				spans = append(spans, [2]int64{i, slot + 4})''','''
                if mode&1!=0 {
                 if slotPending>=0{binary.LittleEndian.PutUint32(out[slotPending:],hashPending)}
                 slotPending,hashPending=slot,h
                }else{binary.LittleEndian.PutUint32(out[slot:],h)}
                if mode&2!=0{rest.add(i,slot+4)}else{spans=append(spans,[2]int64{i,slot+4})}''')
edit('''		t.restart = append(t.restart, exeRestarts(spans, r.size))''','''
        if slotPending>=0{binary.LittleEndian.PutUint32(out[slotPending:],hashPending)}
        if mode&2!=0{rest.flush();t.restart=append(t.restart,rest.rs)}else{t.restart=append(t.restart,exeRestarts(spans,r.size))}''')
edit('if _, clash := t.units[uint32(w)]; clash && w&^0xffffffff == exeTag {','if ma996PointerClash(t.units,w) {')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
