from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='type authSimilarityRun struct {'
assert s.count(old)==1
s=s.replace(old,old+'\n ma1936Packed []byte',1)
i=s.index('func (r *authSimilarityRun) lookupNewest(');j=s.index('func inspectAuthSimilarityRun(',i)
v=s[i:j]
old='if r.ma1934Directory != nil {'
assert v.count(old)==1
v=v.replace(old,'''if r.ma1936Packed!=nil{
  start,end=ma1936Pair(r.ma1936Packed,bucket)
 } else '''+old,1)
s=s[:i]+'''// Read two neighboring 24-bit values at once. Two deliberate zero
// padding bytes keep the final in-bounds word read independent of caller.
func ma1936Packed(dir []uint32) []byte{
 if len(dir)<2 || dir[len(dir)-1]>0xffffff{return nil}
 out:=make([]byte,len(dir)*3+2)
 for i,v:=range dir{
  at:=i*3
  out[at],out[at+1],out[at+2]=byte(v),byte(v>>8),byte(v>>16)
 }
 return out
}
func ma1936Pair(dir []byte,bucket uint64)(uint32,uint32){
 at:=bucket*3
 bits:=binary.LittleEndian.Uint64(dir[at:at+8])
 return uint32(bits&0xffffff),uint32((bits>>24)&0xffffff)
}
'''+v+s[j:]
p.write_text(s)
