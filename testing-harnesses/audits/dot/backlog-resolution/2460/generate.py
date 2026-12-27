from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
start=s.index('type dwDcoreIndex struct {')
end=s.index('// Candidate is one possible set of delta bases',start)
piece=s[start:end]
def body(m):
 a=m.start();line=piece[a:piece.index('\n',a)]
 if line.endswith('}'):return line+'\n'
 b=piece.index('\n}',a)+2
 return piece[a:b]+'\n'
typ=body(re.search(r'^type dwDcoreIndex struct \{',piece,re.M))
typ=typ.replace('type dwDcoreIndex','type compact2460Index').replace('table  []uint64','slots6 [][6]byte\n\ttable  []uint64')
out=['package main\nimport("encoding/binary")\n',typ]
for m in re.finditer(r'^func \(x \*dwDcoreIndex\) (\w+)\(',piece,re.M):
 if m[1] not in {'tableBits','density','sampled','hash0','indexBase','insertMixed','insertM','locate','Match','MatchLocal','near','bestNear'}:continue
 f=body(m).replace('*dwDcoreIndex','*compact2460Index')
 if m[1]=='insertMixed':f=f.replace('x.table[m>>x.tshift]','x.slot6(m>>x.tshift)')
 if m[1] in ('insertM','bestNear'):
  f=f.replace('x.table[slot]','x.slot6(slot)')
  f=f.replace('x.slot6(slot) = tag<<dwDcore_posBits | uint64(voff+1)','x.put6(slot,tag,uint64(voff+1))')
 if m[1]=='MatchLocal':f=f.replace('len(x.table) > 0','len(x.slots6) > 0').replace('return x.matchStep(t, loc)','panic("dense only")')
 out.append(f)
out.append('''
func newCompact2460(b []byte,p dwDcoreParams)(*compact2460Index,error){
 if len(b)>=1<<24 || !p.valid() || p.Step!=0 {return nil,dwDcoreErrParams}
 starts,total,e:=dwDcore_layout([]int64{int64(len(b))});if e!=nil{return nil,e}
 x:=&compact2460Index{p:p,bases:[][]byte{b},starts:starts,total:total}
 x.density();n:=x.tableBits();x.slots6=make([][6]byte,1<<n);x.tmask=1<<n-1;x.tshift=64-n
 x.indexBase(0,b);return x,nil
}
func (x *compact2460Index) slot6(i uint64)uint64{
 e:=x.slots6[i]; lo:=uint64(binary.LittleEndian.Uint32(e[:4]));hi:=uint64(binary.LittleEndian.Uint16(e[4:]))
 return ((hi<<8)|(lo>>24))<<dwDcore_posBits | (lo&0xffffff)
}
func (x *compact2460Index) put6(i,tag,pos uint64){
 if pos==0||pos>0xffffff||tag>0xffffff{panic("compact range")}
 e:=&x.slots6[i];binary.LittleEndian.PutUint32(e[:4],uint32(pos|tag<<24));binary.LittleEndian.PutUint16(e[4:],uint16(tag>>8))
}
''')
Path(sys.argv[2]).write_text('\n'.join(out))
