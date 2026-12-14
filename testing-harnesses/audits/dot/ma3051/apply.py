from pathlib import Path
import sys
p,out=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index("type dwDcoreIndex struct"); b=s.index("// Candidate is one possible set",a)
r=s[a:b]
def edit(x,y):
 global r
 assert r.count(x)==1,(x,r.count(x))
 r=r.replace(x,y)
edit("type dwDcoreIndex struct {","var ma3051SixBytes bool\n\ntype dwDcoreIndex struct {")
edit("\ttable  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty","\ttable  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty\n\ttable6 []byte")
edit("} else {\n\t\tx.table = make([]uint64, 1<<tbits)","} else if ma3051SixBytes && recycle==nil && total>=512<<10 && total<1<<24 {\n\t\tx.table6=make([]byte, (1<<tbits)*6)\n\t} else {\n\t\tx.table = make([]uint64, 1<<tbits)")
edit("touch += x.table[m>>x.tshift]","touch += x.tableCell(m>>x.tshift)")
assert r.count("e := x.table[slot]")==2
r=r.replace("e := x.table[slot]","e := x.tableCell(slot)")
edit("x.table[slot] = tag<<dwDcore_posBits | uint64(voff+1)","x.setTableCell(slot,tag,uint64(voff+1))")
edit("len(t) >= w && len(x.table) > 0","len(t) >= w && (len(x.table) > 0 || len(x.table6)>0)")
where=r.index("// locate maps a virtual offset")
r=r[:where]+'''func (x *dwDcoreIndex) tableCell(i uint64) uint64 {
 if x.table6==nil{return x.table[i]}
 at:=i*6
 b:=x.table6[at:at+6]
 p:=uint64(binary.LittleEndian.Uint32(b[:4]))&0xffffff
 tag:=uint64(binary.LittleEndian.Uint32(b[2:]))>>8
 return tag<<dwDcore_posBits|p
}
func (x *dwDcoreIndex) setTableCell(i,tag,pos uint64) {
 if x.table6==nil{x.table[i]=tag<<dwDcore_posBits|pos;return}
 at:=i*6
 b:=x.table6[at:at+6]
 binary.LittleEndian.PutUint32(b[:4],uint32(pos)|uint32(tag&255)<<24)
 binary.LittleEndian.PutUint16(b[4:],uint16(tag>>8))
}
func (x *dwDcoreIndex) tableBytes()int64 {
 return 8*int64(len(x.table))+int64(len(x.table6))
}

'''+r[where:]
s=s[:a]+r+s[b:]
for x,y in (("int64(len(x.table))*8 + int64(cap(b))","x.tableBytes() + int64(cap(b))"),("int64(len(idx.table)) * 8","idx.tableBytes()")):
 assert s.count(x)==1,x
 s=s.replace(x,y)
out.write_text(s)
