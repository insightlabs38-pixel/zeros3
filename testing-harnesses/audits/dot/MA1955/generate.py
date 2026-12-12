from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func ma1953Scan(')
b=s.index('// rsNorm',a)
v=s[a:b].replace('ma1953Scan(','ma1955Scan(',1)
old='allZero(b[a:e+rsWindow-1])'
assert v.count(old)==1
v=v.replace(old,'ma1955ZeroWords(b[a:e+rsWindow-1])')
helper='''
func ma1955ZeroWords(b []byte)bool{
 for len(b)>=32{
  q:=b[:32]
  if binary.LittleEndian.Uint64(q[:8])|binary.LittleEndian.Uint64(q[8:16])|binary.LittleEndian.Uint64(q[16:24])|binary.LittleEndian.Uint64(q[24:])!=0{return false}
  b=b[32:]
 }
 return allZero(b)
}

'''
s=s[:b]+v+helper+s[b:]
a=s.index('func (p rsParams) ma1953Features(')
b=s.index('// rsPost is one posting',a)
v=s[a:b].replace('ma1953','ma1955')
p.write_text(s[:b]+v+s[b:])
