from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdEncodeFramed(');b=s.index('// xdRecode serializes',a)
r=s[a:b]
q='idx = xdBuildDictIndex(frames, srcs)'
assert r.count(q)==1
r=r.replace(q,'''if lr668Mode.Load()!=0 {
  idx=&xdDictIndex{srcs:srcs}
 }else{
  idx = xdBuildDictIndex(frames, srcs)
 }''')
r=r.replace('idx.windowOnly = o.dictWindow','if idx!=nil{idx.windowOnly = o.dictWindow}')
s=s[:a]+r+s[b:]
a=s.index('func (x *xdDictIndex) candidates(')
q='func (x *xdDictIndex) candidates(f *xdEncFrame) [][]xdDictSeg {'
assert s.count(q)==1
s=s.replace(q,'func (x *xdDictIndex) lr668StockCandidates(f *xdEncFrame) [][]xdDictSeg {')
s=s[:a]+'''var lr668Mode atomic.Int64

func (x *xdDictIndex) candidates(f *xdEncFrame) [][]xdDictSeg {
 mode:=lr668Mode.Load()
 if mode==0{return x.lr668StockCandidates(f)}
 if mode>=2{return x.lr668LiteralCandidates(f,mode==3)}
 var out [][]xdDictSeg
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

func (x *xdDictIndex) lr668LiteralCandidates(f *xdEncFrame, two bool) [][]xdDictSeg {
 type anchor struct{key xdBlockKey; pos, mass int64}
 var anchors []anchor
 for i,op:=range f.ops{
  if op.base>=0||op.n<xdDictGram{continue}
  if i>0 {
   prev:=f.ops[i-1]
   if prev.base>=0{anchors=append(anchors,anchor{xdBlockKey{prev.base,(prev.off+prev.n)>>10},prev.off+prev.n,op.n})}
  }
  if i+1<len(f.ops){
   next:=f.ops[i+1]
   if next.base>=0{
    p:=max(0,next.off-op.n)
    anchors=append(anchors,anchor{xdBlockKey{next.base,p>>10},p,op.n})
   }
  }
 }
 if len(anchors)==0{return nil}
 scores:=map[xdBlockKey]int64{}
 best:=xdDictMax/2
 for _,a:=range anchors{scores[a.key]+=min(a.mass,int64(best))}
 var cand []xdBlockKey
 for k:=range scores{cand=append(cand,k)}
 slices.SortFunc(cand,func(a,b xdBlockKey)int{
  if n:=cmp.Compare(scores[b],scores[a]);n!=0{return n}
  if n:=cmp.Compare(a.base,b.base);n!=0{return n}
  return cmp.Compare(a.blk,b.blk)
 })
 var out [][]xdDictSeg
 for _,k:=range cand{
  if len(out)==2{break}
  n:=min(int64(xdDictMax),int64(len(x.srcs[k.base])))
  if two{n=min(n,16<<10)}
  off:=min(max(0,k.blk<<10-n/2),int64(len(x.srcs[k.base]))-n)
  skip:=false
  for _,v:=range out{
   s:=v[0]
   if s.base==k.base&&s.off<off+n&&off<s.off+s.n{skip=true;break}
  }
  if !skip{out=append(out,[]xdDictSeg{{k.base,off,n}})}
 }
 if two&&len(out)==2 {
  pair:=[]xdDictSeg{out[0][0],out[1][0]}
  slices.SortFunc(pair,func(a,b xdDictSeg)int{
   if a.base!=b.base{return a.base-b.base}
   return cmp.Compare(a.off,b.off)
  })
  return append(out,pair)
 }
 return out
}

'''+s[a:]
p.write_text(s)
