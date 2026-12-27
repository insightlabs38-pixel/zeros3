from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text();a=s.index('type dwDcoreIndex struct {');b=s.index('// Candidate is one possible set of delta bases',a);piece=s[a:b]
def body(m):
 a=m.start();line=piece[a:piece.index('\n',a)]
 if line.endswith('}'):return line+'\n'
 return piece[a:piece.index('\n}',a)+2]+'\n'
typ=body(re.search(r'^type dwDcoreIndex struct \{',piece,re.M)).replace('type dwDcoreIndex','type step2470Index').replace('table  []uint64','low []uint32\n\thigh [][3]byte')
out=['package main\nimport "encoding/binary"\n',typ]
for m in re.finditer(r'^func \(x \*dwDcoreIndex\) (\w+)\(',piece,re.M):
 if m[1] not in {'tableBits','density','locate','insertStep','bestStep','indexStep','matchStep','nextStep','resumes','near'}:continue
 f=body(m).replace('*dwDcoreIndex','*step2470Index')
 if m[1]=='insertStep':
  f=f.replace('e := x.table[slot]','e := x.low[slot]').replace('x.table[slot] = sides<<48 | tag<<dwDcore_stepPosBits | uint64(voff+1)','x.put(slot,tag,uint64(voff+1),sides)').replace('e>>dwDcore_stepPosBits&0xffff == tag','uint64(e>>24)==tag&0xff && uint64(x.high[slot][0])==tag>>8')
 if m[1]=='bestStep':
  f=f.replace('e := x.table[slot]','at:=slot\n e := x.low[at]').replace('if e>>dwDcore_stepPosBits&0xffff != tag {','if uint64(e>>24)!=tag&0xff || uint64(x.high[at][0])!=tag>>8 {').replace('v := int64(e&(1<<dwDcore_stepPosBits-1)) - 1','v := int64(e&0xffffff) - 1').replace('if d := e>>48 ^ sides;','if d := (uint64(x.high[at][1])|uint64(x.high[at][2])<<8)^sides;')
 if m[1]=='indexStep':f=f.replace('touch += x.table[h>>x.tshift]','touch += uint64(x.low[h>>x.tshift])')
 assert 'x.table[' not in f
 out.append(f)
out.append('''
func newStep2470(b []byte,p dwDcoreParams)(*step2470Index,error){
 if len(b)>=1<<24 || !p.valid() || p.Step<=0{return nil,dwDcoreErrParams}
 starts,total,e:=dwDcore_layout([]int64{int64(len(b))});if e!=nil{return nil,e}
 x:=&step2470Index{p:p,bases:[][]byte{b},starts:starts,total:total}
 x.density();n:=x.tableBits();x.low=make([]uint32,1<<n);x.high=make([][3]byte,1<<n)
 x.tmask=1<<n-1;x.tshift=64-n;x.bloom,x.bshift=make([]uint64,1<<(n+2-6)),64-(n+2-6)
 x.indexStep(0,b,1);return x,nil
}
func(x *step2470Index) put(i,tag,pos,sides uint64){
 if pos==0||pos>0xffffff||tag>0xffff||sides>0xffff{panic("slot range")}
 x.low[i]=uint32(pos|tag<<24);x.high[i]=[3]byte{byte(tag>>8),byte(sides),byte(sides>>8)}
}
func(x *step2470Index) full(i int)uint64{
 lo:=uint64(x.low[i]);hi:=x.high[i];tag:=lo>>24|uint64(hi[0])<<8;sides:=uint64(hi[1])|uint64(hi[2])<<8
 return sides<<48|tag<<dwDcore_stepPosBits|lo&0xffffff
}
''')
Path(sys.argv[2]).write_text('\n'.join(out))
