from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
def fn(name):
 a=s.index('func (x *rsIndex) '+name+'(')
 return s[a:s.index('\n}\n',a)+3]
rank,post=fn('rank'),fn('postings')
post=post.replace('postings(','postingsMA1034(',1).replace('k := hi // first posting > h: O(log n) for common fingerprints','''if i==hi || x.hs[i]!=h { return x.nodes[i:i] }
 if i+1==hi || x.hs[i+1]!=h {return x.nodes[i:i+1]}
 k := hi // first posting > h: O(log n) for common fingerprints''')
topstart=rank.index('\n\ttop := func(')
topend=rank.index('\n\tshort :=',topstart)
newtop='''
 top := func(m map[int32]int64,k int) []int32 {
  order:=func(a,b sc) int {return cmp.Or(cmp.Compare(b.s,a.s),cmp.Compare(a.u,b.u))}
  if mode&1==0 || k<1 || len(m)<=k*2 {
   var all []sc
   for u,s:=range m {if ok(u) {all=append(all,sc{u,s})}}
   slices.SortFunc(all,order)
   var out []int32
   for _,c:=range all[:min(len(all),k)] {out=append(out,c.u)}
   return out
  }
  // Root is the worst retained candidate by the same total order.
  var buf [32]sc
  all:=buf[:0]
  if k>len(buf) {all=make([]sc,0,k)}
  down:=func(i int) {
   for {
    left:=2*i+1
    if left>=len(all) {return}
    if right:=left+1;right<len(all)&&order(all[right],all[left])>0{left=right}
    if order(all[i],all[left])>=0 {return}
    all[i],all[left]=all[left],all[i]
    i=left
   }
  }
  for u,s:=range m {
   if !ok(u) {continue}
   a:=sc{u,s}
   if len(all)<k {
    all=append(all,a)
    for i:=len(all)-1;i>0; {
     j:=(i-1)>>1
     if order(all[j],all[i])>=0{break}
     all[i],all[j]=all[j],all[i]
     i=j
    }
   } else if order(a,all[0])<0 {all[0]=a;down(0)}
  }
  slices.SortFunc(all,order)
  if len(all)==0 {return nil}
  out:=make([]int32,len(all))
  for i,c:=range all {out[i]=c.u}
  return out
 }
'''
rank=rank[:topstart]+newtop+rank[topend:]
start=rank.index('\n\tvar out []rsCand\n')
end=rank.index('\n\tslices.SortFunc(out,',start)
previous=rank[start:end].replace('var out []rsCand','',1)
invert='''
 var out []rsCand
 if mode&2==0 {
  '''+previous+'''
 } else {
  out=make([]rsCand,len(short))
  words:=(len(tf)+63)/64
  for i,u:=range short {
   l:=max(lt,x.lvl[u])
   out[i]=rsCand{u:u,w:int64(1)<<l,lvl:l,share:share}
  }
  var shared []uint64
  if mode&4!=0 {shared=make([]uint64,len(short)*words)}
  set:=func(i,j int) {
   c:=&out[j]
   if c.bits==nil {
    if shared!=nil {c.bits=shared[j*words:(j+1)*words:(j+1)*words]} else {c.bits=make([]uint64,words)}
   }
   c.bits[i/64]|=1<<(i%64)
   c.cov+=c.weight(i)
  }
  for i,f:=range tf {
   ps:=pl[i]
   if len(ps)<len(short) {
    var prev int32=-1
    for _,u:=range ps {
     if u==prev {continue}
     prev=u
     if j,ok:=slices.BinarySearch(short,u);ok&&f.lvl>=out[j].lvl {set(i,j)}
    }
   } else {
    for j:=range out {
     c:=&out[j]
     if f.lvl>=c.lvl&&rsHolds(ps,c.u) {set(i,j)}
    }
   }
  }
  for i:=range out {out[i].cov=min(size,out[i].cov)}
  out=slices.DeleteFunc(out,func(c rsCand)bool{return c.cov<=0})
  if len(out)==0 {return nil}
 }
'''
rank=rank[:start]+invert+rank[end:]
rank=rank.replace('rank(v int32,','rankMA1034(mode int,v int32,',1).replace('ps := x.postings(f.h)','ps := x.postings(f.h)\n  if mode&8!=0 {ps=x.postingsMA1034(f.h)}',1)
# The posting variant must not execute the old lookup.
rank=rank.replace('ps := x.postings(f.h)\n  if mode&8!=0 {ps=x.postingsMA1034(f.h)}','var ps []int32\n  if mode&8!=0 {ps=x.postingsMA1034(f.h)} else {ps=x.postings(f.h)}')
(p/'src'/'ma1034_variants_test.go').write_text('package main\nimport ("slices";"cmp")\n'+post+'\n'+rank)
