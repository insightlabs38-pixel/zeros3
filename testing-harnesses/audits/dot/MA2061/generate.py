from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (x *xdDictIndex) window('); b=s.index('func (x *xdDictIndex) candidates(',a)
r=s[a:b]
q='by := x.blocks(need, block)'
assert r.count(q)==1
r=r.replace(q,q+'''
 if ma2057Mode.Load()!=0 { return x.ma2057Window(by,block) }
''')
fn='''var ma2057Mode atomic.Int64

func (x *xdDictIndex) ma2057Window(by map[xdBlockKey][]int32, block int64) []xdDictSeg {
 type point struct{k xdBlockKey; n int}
 pts:=make([]point,0,len(by))
 for k, l:=range by { pts=append(pts,point{k,len(l)}) }
 slices.SortFunc(pts,func(a,b point)int{
  if a.k.base!=b.k.base{return a.k.base-b.k.base}
  return cmp.Compare(a.k.blk,b.k.blk)
 })
 nb:=int64(xdDictMax)/block
 best,bk:=0,xdBlockKey{}
 for len(pts)>0{
  m:=1
  for m<len(pts)&&pts[m].k.base==pts[0].k.base{m++}
  v:=pts[:m]
  // Both candidate classes are monotone within a single base.
  for _,startOffset:=range []int64{0,1-nb}{
   lo,hi,total:=0,0,0
   for _, k:=range v{
    start:=k.k.blk+startOffset
    if start<0{continue}
    for hi<len(v)&&v[hi].k.blk<start+nb{
     total+=v[hi].n
     hi++
    }
    for lo<hi&&v[lo].k.blk<start{
     total-=v[lo].n
     lo++
    }
    if total>best||total==best&&total>0&&(k.k.base<bk.base||k.k.base==bk.base&&start<bk.blk){
     best,bk=total,xdBlockKey{k.k.base,start}
    }
   }
  }
  pts=pts[m:]
 }
 if best==0{return nil}
 off:=bk.blk*block
 if n:=min(int64(xdDictMax),int64(len(x.srcs[bk.base]))-off);n>0{
  return []xdDictSeg{{bk.base,off,n}}
 }
 return nil
}

'''
# cmp is already used by the pinned engine.
assert '"cmp"' in s
q1=r.index("func (x *xdDictIndex) window(")
q2=r.index("\n",r.index("by := x.blocks(need, block)",q1))+1
fn=fn[fn.index("func (x *xdDictIndex) ma2057Window"):]
body=fn[fn.index(" type point"):]
p.write_text(s[:a]+r[q1:q2]+body+s[b:])
