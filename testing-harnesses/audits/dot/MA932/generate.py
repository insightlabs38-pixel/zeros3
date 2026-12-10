from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma925/source/zeros3.go').read_text()
a=s.index('type carRef struct {')
b=s.index('// carSniff is',a)
r=s[a:b]
def f(old,new,count=1):
 global r
 assert r.count(old)==count,(old,r.count(old))
 r=r.replace(old,new)
a0=r.index('type carRef struct {');a1=r.index('// carRep is',a0)
r=r[:a0]+'''type carRef struct {
 sum [32]byte
 length uint32 // parser bounds both native and persisted sections below carMaxBlock
 tag int32 // nonnegative prefix index, negative -1 minus exact-CID index
}

'''+r[a1:]
f('refs       []carRef','refs       []carRef\n exactCIDs [][]byte\n sourceOffsets []int64 // populated only for an analysis object')
f('if r.derived {','if r.tag>=0 {',3)
f('rep.prefixes[r.prefix]','rep.prefixes[r.tag]',2)
f('return r.cid','return rep.exactCIDs[-1-int(r.tag)]')
f('return int64(len(r.cid))','return int64(len(rep.exactCIDs[-1-int(r.tag)]))')
f('carUvarintWidth(uint64(cl+r.length)) + cl + r.length','carUvarintWidth(uint64(cl+int64(r.length))) + cl + int64(r.length)')
f('r := carRef{sum: sum, length: int64(len(e.data)), srcOff: base + e.dataOff}','r := carRef{sum: sum, length: uint32(len(e.data))}\n rep.sourceOffsets=append(rep.sourceOffsets,base+e.dataOff)')
f('r.derived, r.prefix = true, k','r.tag=int32(k)')
f('r.cid = append([]byte(nil), e.cid.Raw...)','r.tag=-1-int32(len(rep.exactCIDs))\n rep.exactCIDs=append(rep.exactCIDs,append([]byte(nil),e.cid.Raw...))')
f('uint64(r.prefix)+1','uint64(r.tag)+1')
f('tail = binary.AppendUvarint(tail, uint64(len(r.cid)))\n\t\t\ttail = append(tail, r.cid...)','cid:=rep.exactCIDs[-1-int(r.tag)]\n tail=binary.AppendUvarint(tail,uint64(len(cid)))\n tail=append(tail,cid...)')
f('r.sum, r.length = tbl[k-1].sum, tbl[k-1].ln','r.sum,r.length=tbl[k-1].sum,uint32(tbl[k-1].ln)')
f('if r.cid, err = take(l); err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}','''cid,err:=take(l)
  if err!=nil{return nil,err}
  r.tag=-1-int32(len(rep.exactCIDs));rep.exactCIDs=append(rep.exactCIDs,cid)''')
f('r.derived, r.prefix = true, int(m-1)','r.tag=int32(m-1)')
f('c.getExact(r.sum, r.length)','c.getExact(r.sum,int64(r.length))')
f('b.putRange(src, r.srcOff, r.length, r.sum)','b.putRange(src,rep.sourceOffsets[i],int64(r.length),r.sum)')
assert 'r.srcOff' not in r and 'r.cid' not in r and 'r.derived' not in r
(p/'candidate/zeros3.go').write_text(s[:a]+r+s[b:])
