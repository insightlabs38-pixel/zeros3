from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (p rsParams) features(')
b=s.index('// sketchFeaturesAt streams',a)
v=s[a:b].replace('features(b []byte)','ma1948Features(b []byte)',1)
old='parts := (n + slice - 1) / slice'
assert v.count(old)==1
v=v.replace(old,old+'''
 if parts==1 {
  level:=lvl0
  out:=rsScan(nil,b,0,n,0,&level,2*p.MaxFeat+64)
  return rsNorm(out,level),level
 }''',1)
s=s[:b]+v+s[b:]
a=s.index('func (p rsParams) sketchFeaturesAt(')
b=s.index('// rsPost is one posting',a)
v=s[a:b].replace('sketchFeaturesAt(r io.ReaderAt, size int64, k int)','ma1948SketchFeaturesAt(r io.ReaderAt,size int64,k int,scratch *[]byte)',1)
old='buf := make([]byte, rsWindow-1+1<<20)'
assert v.count(old)==1
v=v.replace(old,'''const window=rsWindow-1+1<<20
 if cap(*scratch)<window{*scratch=make([]byte,window)}
 buf:=(*scratch)[:window]''',1)
p.write_text(s[:b]+v+s[b:])
