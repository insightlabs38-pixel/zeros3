from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]); ref=Path(sys.argv[2]); stock=p.read_text()
a0=stock.index('func authSketchAt('); a1=stock.index('\n// authSrcCalls',a0)
b0=stock.index('func (p rsParams) sketchFeaturesAt('); b1=stock.index('\n// rsPost',b0)
ref.write_text('package main\nimport "io"\n'+stock[a0:a1].replace('func authSketchAt(', 'func ma2249StockSketchAt(', 1)+stock[b0:b1].replace('func (p rsParams) sketchFeaturesAt(r', 'func ma2249StockCombined(p rsParams,r', 1))
subprocess.run([sys.executable,'ma2248/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func authSketchAt('); a1=s.index('func (a *authSketch) addFullWindows(',a)
s=s[:a]+s[a1:]
s=s.replace('func ma2248SketchAt(', 'func authSketchAt(',1)
a=s.index('func (p rsParams) sketchFeaturesAt('); z=s.index('\n// rsPost',a); q=s[a:z]
x=q.index('\n        if ma2248Direct.Load(){');y=q.index('\n\t\tw := buf[:tail+m]',x)
q=q[:x]+'\n sk.addFullWindows(buf[tail-min(tail,xdWindow-1):tail+m])'+q[y:]
old='''	var ring [xdWindow]byte
	var h uint64
	n := 0
'''
assert q.count(old)==1;q=q.replace(old,'')
s=s[:a]+q+s[z:]
assert 'ma2248' not in s
p.write_text(s)
