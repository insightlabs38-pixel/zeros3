from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
at=s.index('// Bytes is the index\'s retained size.',s.index('func newRSIndex('))
impl='''
type ma1947RSWide struct { hash []uint64; node []int32 }
func (p ma1947RSWide) Len() int { return len(p.hash) }
func (p ma1947RSWide) Less(i,j int) bool {
 return p.hash[i]<p.hash[j] || p.hash[i]==p.hash[j] && p.node[i]<p.node[j]
}
func (p ma1947RSWide) Swap(i,j int){
 p.hash[i],p.hash[j]=p.hash[j],p.hash[i]
 p.node[i],p.node[j]=p.node[j],p.node[i]
}
func ma1947NewRSIndex(p rsParams, feats [][]rsFeat, lvl []uint8, direct, cursor bool)*rsIndex{
 n:=0
 for _,f:=range feats{n+=len(f)}
 b:=min(max(bits.Len(uint(n/4)),8),22)
 x:=&rsIndex{p:p,hs:make([]uint64,n),nodes:make([]int32,n),dir:make([]uint32,1<<b+1),shift:uint8(64-b),feats:feats,lvl:lvl}
 for _,fs:=range feats{for _,f:=range fs{x.dir[f.h>>x.shift+1]++}}
 for k:=1;k<len(x.dir);k++{x.dir[k]+=x.dir[k-1]}
 next:=x.dir[:len(x.dir)-1]
 if !cursor{next=slices.Clone(next)}
 var post []rsPost
 if !direct{post=make([]rsPost,n)}
 for v,fs:=range feats{
  for _,f:=range fs{
   k:=f.h>>x.shift
   i:=next[k]
   if direct{x.hs[i],x.nodes[i]=f.h,int32(v)}else{post[i]=rsPost{f.h,int32(v)}}
   next[k]++
  }
 }
 if cursor{
  // Scatter advanced each start to the cumulative end of its bucket.
  // Entries were written in owner order, just as in the copied cursor.
  copy(x.dir[1:],x.dir[:len(x.dir)-1]);x.dir[0]=0
 }
 for k:=range len(x.dir)-1{
  lo,hi:=int(x.dir[k]),int(x.dir[k+1])
  if hi-lo<2{continue}
  if !direct{
   slices.SortFunc(post[lo:hi],func(a,b rsPost)int{return cmp.Or(cmp.Compare(a.h,b.h),cmp.Compare(a.node,b.node))})
  }else if hi-lo<=16{
   // Owner IDs are already ascending for equal hashes; preserve ties.
   for i:=lo+1;i<hi;i++{
    h,u:=x.hs[i],x.nodes[i];j:=i
    for j>lo&&x.hs[j-1]>h{x.hs[j],x.nodes[j]=x.hs[j-1],x.nodes[j-1];j--}
    x.hs[j],x.nodes[j]=h,u
   }
  }else{
   sort.Sort(ma1947RSWide{x.hs[lo:hi],x.nodes[lo:hi]})
  }
 }
 if !direct{for k,q:=range post{x.hs[k],x.nodes[k]=q.h,q.node}}
 return x
}

'''
p.write_text(s[:at]+impl+s[at:])
