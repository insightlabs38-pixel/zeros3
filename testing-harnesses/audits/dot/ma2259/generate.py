from pathlib import Path
import sys
p=Path(sys.argv[1]);refs=Path(sys.argv[2]);s=p.read_text()
a=s.index('func authFeatures('); z=s.index('\n// authSketchAt',a)
b=s.index('func (p rsParams) features('); y=s.index('\n// sketchFeaturesAt',b)
q,alt=s[a:z],s[b:y]
refs.write_text('package main\nimport ("runtime";"slices";"sync")\n'+q.replace('func authFeatures(', 'func ma2259StockBottom(',1)+alt.replace('func (p rsParams) features(b', 'func ma2259StockRegion(p rsParams,b',1))
needle='parts := (n + slice - 1) / slice'
assert q.count(needle)==alt.count(needle)==1
q=q.replace(needle,needle+'''
 if parts==1{
  sk:=authSketch{k:k}
  h:=xdWindowHash(b)
  sk.add(xdMix(h))
  for i,in:=range b[xdWindow:]{
   h=(h-(uint64(b[i])+1)*xdPow)*xdP+uint64(in)+1
   sk.add(xdMix(h))
  }
  return sk.out
 }
''')
alt=alt.replace(needle,needle+'''
 if parts==1{
  fs:=rsScan(nil,b,0,n,0,&lvl0,2*p.MaxFeat+64)
  return rsNorm(fs,lvl0),lvl0
 }
''')
p.write_text(s[:a]+q+s[z:b]+alt+s[y:])
