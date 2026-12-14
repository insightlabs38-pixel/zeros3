from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p=s.index("type dwDcoreIndex struct");q=s.index("// Candidate is one possible set",p)
r=s[p:q]
def edit(a,b):
 global r
 assert r.count(a)==1,(a,r.count(a))
 r=r.replace(a,b)
edit("type dwDcoreIndex struct {","var ma3061Split bool\n\ntype dwDcoreIndex struct {")
edit("table  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty","table  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty\n hot []uint32\n cold []uint16")
edit("} else {\n\t\tx.table = make([]uint64, 1<<tbits)","} else if ma3061Split && recycle==nil && total>=512<<10 && total<1<<24 {\n\t\tx.hot=make([]uint32,1<<tbits)\n\t\tx.cold=make([]uint16,1<<tbits)\n\t} else {\n\t\tx.table = make([]uint64, 1<<tbits)")
edit("touch += x.table[m>>x.tshift]","if x.hot!=nil{touch+=uint64(x.hot[m>>x.tshift])}else{touch+=x.table[m>>x.tshift]}")
edit('''		e := x.table[slot]
		if e == 0 {
			if n >= x.p.Slots {''','''		pos,same:=x.tableProbe(slot,tag)
		if pos == 0 {
			if n >= x.p.Slots {''')
edit("x.table[slot] = tag<<dwDcore_posBits | uint64(voff+1)","x.setTableCell(slot,tag,uint64(voff+1))")
edit("if e>>dwDcore_posBits == tag {\n\t\t\tn++","if same {\n\t\t\tn++")
edit("len(t) >= w && len(x.table) > 0","len(t) >= w && (len(x.table)>0||len(x.hot)>0)")
edit('''		e := x.table[slot]
		if e == 0 {
			break
		}
		if e>>dwDcore_posBits == tag {
			v := int64(e&dwDcore_posMask) - 1''','''		pos,same:=x.tableProbe(slot,tag)
		if pos==0 {
			break
		}
		if same {
			v := int64(pos) - 1''')
i=r.index("// locate maps a virtual offset")
r=r[:i]+'''func (x *dwDcoreIndex) tableProbe(i,tag uint64)(uint64,bool){
 if x.hot==nil{
  e:=x.table[i]
  return e&dwDcore_posMask,e>>dwDcore_posBits==tag
 }
 cell:=x.hot[i]
 pos:=uint64(cell&0xffffff)
 return pos, pos!=0&&cell>>24==uint32(tag&255)&&x.cold[i]==uint16(tag>>8)
}
func (x *dwDcoreIndex) tableCell(i uint64) uint64{
 if x.hot==nil{return x.table[i]}
 lo:=x.hot[i]
 tag:=uint64(x.cold[i])<<8|uint64(lo>>24)
 return tag<<dwDcore_posBits|uint64(lo&0xffffff)
}
func (x *dwDcoreIndex) setTableCell(i,tag,pos uint64){
 if x.hot==nil{x.table[i]=tag<<dwDcore_posBits|pos;return}
 x.hot[i]=uint32(pos)|uint32(tag&255)<<24
 x.cold[i]=uint16(tag>>8)
}
func (x *dwDcoreIndex) tableBytes()int64{
 return 8*int64(len(x.table))+4*int64(len(x.hot))+2*int64(len(x.cold))
}

'''+r[i:]
s=s[:p]+r+s[q:]
x="int64(len(x.table))*8 + int64(cap(b))";assert s.count(x)==1
b.write_text(s.replace(x,"x.tableBytes() + int64(cap(b))",1))
