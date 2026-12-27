from pathlib import Path
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
def get(a,b):
 i=s.index(a);j=s.index(b,i);return s[i:j]
m=get('func (x *dwDcoreWIndex) matchWindowFrom(', 'func (x *dwDcoreWIndex) near(')
m=m.replace('matchWindowFrom(','matchWindowBound2019(',1).replace('x.near(','x.nearBound2019(').replace('if x.sampled(h) && (stride == 1 || (i-start)%stride == 0) {','if x.sampled(h) && (stride == 1 || (i-start)%stride == 0) && n+loc<len(t)-start {').replace('x.bestNear(','x.bestNearBound2019(')
n=get('func (x *dwDcoreWIndex) near(', 'func (x *dwDcoreWIndex) bestNear(')
n=n.replace(' near(', ' nearBound2019(',1).replace('f := v.forward(o, t[i:])','if n>=len(t)-lo { boundSkip2019.Add(1);break };f:=v.forward(o,t[i:])').replace('bk := min(int64(i-lo), o)\n\t\tb := v.backward','bk := min(int64(i-lo), o)\n if int64(f)+bk<=int64(n){boundSkip2019.Add(1);continue}\n b:=v.backward')
b=get('func (x *dwDcoreWIndex) bestNear(', '// WStats reports encoder resources.')
b=b.replace(' bestNear(', ' bestNearBound2019(',1).replace('for probe := 0; probe < x.p.MaxProbe; probe++ {','for probe:=0;probe<x.p.MaxProbe;probe++{if score>=len(t)-lo{boundSkip2019.Add(1);break}').replace('o := int64(e&dwDcore_posMask) - 1','o:=int64(e&dwDcore_posMask)-1\n penalty:=0;if loc>0&&(hint<0||o-hint>dwDcoreNearRadius||hint-o>dwDcoreNearRadius){penalty=loc}\n if min(int64(len(t)-i),x.size-o)+min(int64(i-lo),o)-int64(penalty)<=int64(score){boundSkip2019.Add(1);slot=(slot+1)&x.tmask;continue}')
e=get('func dwDcoreWEncode(', 'func dwDcore_writeTable(').replace('func dwDcoreWEncode(', 'func dwDcoreWEncodeBound2019(',1).replace('idx.matchWindowFrom(', 'idx.matchWindowBound2019(')
(d/'bound_test.go').write_text('package main\nimport("io";"sync";"sync/atomic";"crypto/sha256";"slices")\nvar boundSkip2019 atomic.Int64\n'+m+n+b+e)
