from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2248/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func authFeatures(');z=s.index('\n// authSketchAt',a);q=s[a:z]
needle='parts := (n + slice - 1) / slice'
assert q.count(needle)==1
q=q.replace(needle,needle+'''
 if parts==1&&ma2254Inline.Load(){
  sk:=authSketch{k:k}
  sk.addFullWindows(b)
  return sk.out
 }
''')
s=s[:a]+'var ma2254Inline atomic.Bool\n'+q+s[z:]
a=s.index('func (p rsParams) features(');z=s.index('\n// sketchFeaturesAt',a);q=s[a:z]
assert q.count(needle)==1
q=q.replace(needle,needle+'''
 if parts==1&&ma2254Inline.Load(){
  fs:=rsScan(nil,b,0,n,0,&lvl0,2*p.MaxFeat+64)
  return rsNorm(fs,lvl0),lvl0
 }
''')
p.write_text(s[:a]+q+s[z:])
