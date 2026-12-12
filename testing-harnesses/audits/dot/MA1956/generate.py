from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func ma1955ZeroWords(')
guard='''
func ma1956Scan(out []rsFeat,b []byte,a,e int,base int64,lvl *uint8,limit int)[]rsFeat{
 if e-a>=16<<10{
  q:=b[a:e+rsWindow-1]
  sites:=[]int{0,len(q)/2,3*(len(q)/4),len(q)-8}
  var sample uint64
  for _,i:=range sites{sample|=binary.LittleEndian.Uint64(q[i:i+8])}
  if sample==0&&bits.LeadingZeros64(dwDcore_rollInit(q[:rsWindow])*rsSampleK)<int(*lvl)&&ma1955ZeroWords(q){
   return out
  }
 }
 // Keep the stock rolling loop a separate declaration, so normal
 // fingerprints do not pay for a larger hot-loop register context.
 return rsScan(out,b,a,e,base,lvl,limit)
}

'''
s=s[:a]+guard+s[a:]
a=s.index('func (p rsParams) ma1955Features(')
b=s.index('// rsPost is one posting',a)
v=s[a:b].replace('ma1955','ma1956')
p.write_text(s[:b]+v+s[b:])
