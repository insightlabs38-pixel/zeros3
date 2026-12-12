from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func rsScan(')
b=s.index('// rsNorm',a)
v=s[a:b].replace('func rsScan(','func ma1953Scan(',1)
old='h := dwDcore_rollInit(b[a : a+rsWindow])'
assert v.count(old)==1
v=v.replace(old,old+'''
 // Every window in a proven all-zero span has this same rolling
 // hash. Skip only if it would contribute no window at this level.
 if e-a>=16<<10 && b[a]==0 && b[a+(e-a)/2]==0 && b[e+rsWindow-2]==0 &&
    bits.LeadingZeros64(h*rsSampleK)<int(*lvl) && allZero(b[a:e+rsWindow-1]){
  return out
 }
''',1)
s=s[:b]+v+s[b:]
a=s.index('func (p rsParams) features(')
b=s.index('// rsPost is one posting',a)
v=s[a:b].replace('features(b []byte)','ma1953Features(b []byte)',1)
v=v.replace('sketchFeaturesAt(r io.ReaderAt, size int64, k int)','ma1953SketchFeaturesAt(r io.ReaderAt,size int64,k int)',1)
v=v.replace('rsScan(', 'ma1953Scan(')
p.write_text(s[:b]+v+s[b:])
