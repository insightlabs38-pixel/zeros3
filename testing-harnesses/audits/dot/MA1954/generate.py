from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (x *rsIndex) postings(')
b=s.index('func rsHolds',a)
v=s[a:b].replace('postings(h uint64) []int32','ma1954Bounds(h uint64,fast bool)(int,int)',1)
old='i, j := lo, hi // first posting >= h'
assert v.count(old)==1
v=v.replace(old,'''if fast&&hi-lo<=8{
  i:=lo
  for i<hi&&x.hs[i]<h{i++}
  end:=i
  for end<hi&&x.hs[end]==h{end++}
  return i,end
 }
 '''+old,1).replace('return x.nodes[i:k]','return i,k',1)
s=s[:b]+v+s[b:]
a=s.index('func (x *rsIndex) rank(')
b=s.index('func (c *rsCand) weight',a)
v=s[a:b].replace('rank(v int32, size int64, ok func(int32) bool, extra []int32, share []int32)','ma1954Rank(v int32,size int64,ok func(int32)bool,extra []int32,share []int32,mode int)',1)
old='pl := make([][]int32, len(tf))'
assert v.count(old)==1
v=v.replace(old,'''type bounds struct{lo,hi uint32}
 var pl [][]int32
 var spans []bounds
 if mode&1==0{pl=make([][]int32,len(tf))}else{spans=make([]bounds,len(tf))}
 posting:=func(i int)[]int32{
  if mode&1==0{return pl[i]}
  b:=spans[i];return x.nodes[b.lo:b.hi]
 }''',1)
old='ps := x.postings(f.h)\n\t\tpl[i] = ps'
assert v.count(old)==1
v=v.replace(old,'''lo,hi:=x.ma1954Bounds(f.h,mode&2!=0)
  ps:=x.nodes[lo:hi]
  if mode&1==0{pl[i]=ps}else{spans[i]=bounds{uint32(lo),uint32(hi)}}''',1).replace('rsHolds(pl[i], u)','rsHolds(posting(i),u)')
old='''top := func(m map[int32]int64, k int) []int32 {
		var all []sc'''
assert v.count(old)==1
v=v.replace(old,'''top:=func(m map[int32]int64,k int)[]int32{
  if mode&4!=0&&k>0&&len(m)>k{
   return ma1954Top(m,k,ok)
  }
  var all []sc''',1)
helper='''
type ma1954Score struct{ u int32; score int64 }
func ma1954Better(a,b ma1954Score)bool{return a.score>b.score||a.score==b.score&&a.u<b.u}
func ma1954Top(m map[int32]int64,k int,ok func(int32)bool)[]int32{
 a:=make([]ma1954Score,0,k)
 sift:=func(i int){
  for{
   child:=i*2+1
   if child>=len(a){return}
   if child+1<len(a)&&ma1954Better(a[child],a[child+1]){child++}
   if !ma1954Better(a[i],a[child]){return}
   a[i],a[child]=a[child],a[i];i=child
  }
 }
 for u,score:=range m{
  if !ok(u){continue}
  v:=ma1954Score{u,score}
  if len(a)<k{
   a=append(a,v)
   if len(a)==k{for i:=len(a)/2-1;i>=0;i--{sift(i)}}
  }else if ma1954Better(v,a[0]){a[0]=v;sift(0)}
 }
 slices.SortFunc(a,func(a,b ma1954Score)int{return cmp.Or(cmp.Compare(b.score,a.score),cmp.Compare(a.u,b.u))})
 out:=make([]int32,len(a))
 for i,x:=range a{out[i]=x.u}
 return out
}

'''
p.write_text(s[:b]+v+helper+s[b:])
