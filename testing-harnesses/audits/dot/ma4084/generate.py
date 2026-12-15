from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repCLcountCompactSlots(')
j=s.index('// Count actual physical IL slots',i)
p=s[i:j]
old='bodies []repCLBodyInfo) (int, error) {'
assert p.count(old)==1
p=p.replace(old,'bodies []repCLBodyInfo, knownTable, knownIL int) (int,error) {',1)
a0=p.index('\tfor t, tb := range f.Tables')
b0=p.index('\n\tif f.HasBlob',a0)
p=p[:a0]+'''    if knownTable>=0&&knownIL>=0 {
        count=knownTable
        if !add(knownIL){return 0,repCLlimit("IL slot metadata")}
    }else{
'''+p[a0:b0]+'''    }
'''+p[b0:]
s=s[:i]+p+s[j:]
old='capacity, err := repCLcountCompactSlots(f, buf, c.Blobs, c.Marks, bodies)'
assert s.count(old)==1
s=s.replace(old,'''knownTable,knownIL:=-1,-1
    if ma4084Mode&1!=0{knownTable,knownIL=slotCount,ilCount}
    capacity, err := repCLcountCompactSlots(f, buf, c.Blobs, c.Marks, bodies,knownTable,knownIL)''')
old='ilSlots, err := repCLcompactILSlotsAt(bodySource, bodies, make([]repCLSlot, 0, ilCount))'
assert s.count(old)==1
s=s.replace(old,'''var ilSlots []repCLSlot
    if ma4084Mode&2!=0{
        ilSlots,err=ma4084EmitILSlots(bodies,make([]repCLSlot,0,ilCount),ilCount)
    }else{
        ilSlots,err=repCLcompactILSlotsAt(bodySource,bodies,make([]repCLSlot,0,ilCount))
    }''')
i=s.index('func repCLcompactILSlotsAt(')
j=s.index('// Port source:',i)
p=s[i:j]
old='if cap(dst)-len(dst) < count {'
assert p.count(old)==1
p=p.replace(old,'''return ma4084EmitILSlots(bodies,dst,count)
}

func ma4084EmitILSlots(bodies []repCLBodyInfo,dst []repCLSlot,count int)([]repCLSlot,error){
    if cap(dst)-len(dst)<count {''')
old='repCLsortSlots(out)\n\treturn out, nil'
assert p.count(old)==1
p=p.replace(old,'''if len(out)-len(dst)!=count{return nil,repCLbad("IL slot count changed")}
    repCLsortSlots(out)
    return out,nil''')
b.write_text(s[:i]+p+s[j:])
