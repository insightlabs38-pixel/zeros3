from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (x *dwDcoreIndex) MatchLocal(')
j=s.index('// near returns',i)
m=s[i:j]
i=s.index("func (x *dwDcoreIndex) near("); j=s.index('// best probes',i)
n=s[i:j]
i=s.index("func (x *dwDcoreIndex) bestNear("); j=s.index('// Candidate is one possible',i)
b=s[i:j]
v="""
func lr651MinPrefix(a,b []byte,minimum int) int {
 if len(a)<minimum || len(b)<minimum {return 0}
 if minimum<8 {return dwDcore_commonPrefix(a,b)}
 if binary.LittleEndian.Uint64(a)!=binary.LittleEndian.Uint64(b){return 0}
 return 8+dwDcore_commonPrefix(a[8:],b[8:])
}
"""
v+=n.replace(') near(',') lr651NearGuard(').replace('dwDcore_commonPrefix(src[o:], t[i:])','lr651MinPrefix(src[o:],t[i:],x.p.MinCopy)')
v+=b.replace(') bestNear(',') lr651BucketGuard(').replace('dwDcore_commonPrefix(src[o:], t[i:])','lr651MinPrefix(src[o:],t[i:],x.p.Window)')
for name,near,bucket,bits in [('Near',1,0,0),('Bucket',0,1,0),('Both',1,1,0),('Half',0,0,1),('Quarter',0,0,2)]:
 f=m.replace(') MatchLocal(',') lr651'+name+'(')
 if near:f=f.replace("x.near(","x.lr651NearGuard(")
 if bucket:f=f.replace("x.bestNear(","x.lr651BucketGuard(")
 if bits:f=f.replace("if x.sampled(h) {",f"if (h*dwDcore_sampleK)>>(64-x.nbits-{bits})==0 {{")
 v+=f
Path(sys.argv[2]).write_text('package main\nimport "encoding/binary"\n'+v)
