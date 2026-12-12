from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("// rsIndex is the posting index")
b=a
span='''// rsPostingSpan sorts wide buckets directly in the paired arrays.
type rsPostingSpan struct { hash []uint64; node []int32 }
func (p rsPostingSpan) Len() int {return len(p.hash)}
func (p rsPostingSpan) Less(i,j int)bool{
 return p.hash[i]<p.hash[j]||p.hash[i]==p.hash[j]&&p.node[i]<p.node[j]
}
func (p rsPostingSpan) Swap(i,j int){
 p.hash[i],p.hash[j]=p.hash[j],p.hash[i]
 p.node[i],p.node[j]=p.node[j],p.node[i]
}

'''
s=s[:a]+span+s[b:]
a=s.index('func newRSIndex(')
b=s.index('// Bytes is the index',a)
v=s[a:b]
start=v.index('\tpost := make([]rsPost, n)')
v=v[:start]+''' // Use the directory starts as scatter cursors. There is no
 // separate copy: after scatter each entry is its bucket's end.
 for v,fs:=range feats{
  for _,f:=range fs{
   k:=f.h>>x.shift
   i:=x.dir[k]
   x.hs[i],x.nodes[i]=f.h,int32(v)
   x.dir[k]++
  }
 }
 copy(x.dir[1:],x.dir[:len(x.dir)-1])
 x.dir[0]=0
 for k:=range len(x.dir)-1{
  lo,hi:=int(x.dir[k]),int(x.dir[k+1])
  if hi-lo<=16{
   // This stable short sort preserves ascending owner IDs
   // at equal hashes, because scatter visited owners in order.
   for i:=lo+1;i<hi;i++{
    h,u:=x.hs[i],x.nodes[i]
    j:=i
    for j>lo&&x.hs[j-1]>h{
     x.hs[j],x.nodes[j]=x.hs[j-1],x.nodes[j-1]
     j--
    }
    x.hs[j],x.nodes[j]=h,u
   }
  }else{
   sort.Sort(rsPostingSpan{x.hs[lo:hi],x.nodes[lo:hi]})
  }
 }
 return x
}

'''
p.write_text(s[:a]+v+s[b:])
