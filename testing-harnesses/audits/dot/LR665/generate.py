from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdEncodeFramed(');b=s.index('// xdRecode serializes',a)
r=s[a:b]
q='idx = xdBuildDictIndex(frames, srcs)'
assert r.count(q)==1
r=r.replace(q,'''if lr665Mode.Load()==1 {
  idx=&xdDictIndex{srcs:srcs}
 }else if lr665Mode.Load()!=3 {
  idx = xdBuildDictIndex(frames, srcs)
 }''')
r=r.replace('idx.windowOnly = o.dictWindow','if idx!=nil{idx.windowOnly = o.dictWindow}')
s=s[:a]+r+s[b:]
a=s.index('func (x *xdDictIndex) candidates(')
q='func (x *xdDictIndex) candidates(f *xdEncFrame) [][]xdDictSeg {'
assert s.count(q)==1
s=s.replace(q,'func (x *xdDictIndex) lr665StockCandidates(f *xdEncFrame) [][]xdDictSeg {')
s=s[:a]+'''var lr665Mode atomic.Int64

func (x *xdDictIndex) candidates(f *xdEncFrame) [][]xdDictSeg {
 mode:=lr665Mode.Load()
 if mode==0{return x.lr665StockCandidates(f)}
 var out [][]xdDictSeg
 if mode==2{out=x.lr665StockCandidates(f)}
 var mass [xdMaxBases]int64
 var longest [xdMaxBases]xdOp
 for _,op:=range f.ops{
  if op.base<0{continue}
  mass[op.base]+=op.n
  if op.n>longest[op.base].n{longest[op.base]=op}
 }
 for wanted:=0;wanted<2;wanted++{
  k:=-1
  for i,v:=range mass{if v>0&&(k<0||v>mass[k]){k=i}}
  if k<0{break}
  mass[k]=0
  cap:=min(int64(xdDictMax),int64(len(x.srcs[k])))
  op:=longest[k]
  center:=op.off+op.n/2
  lo:=min(max(0,(center-cap/2)&^1023),int64(len(x.srcs[k]))-cap)
  seg:=[]xdDictSeg{{k,lo,cap}}
  dup:=false
  for _,c:=range out{if slices.Equal(c,seg){dup=true;break}}
  if !dup{out=append(out,seg)}
 }
 return out
}

'''+s[a:]
p.write_text(s)
