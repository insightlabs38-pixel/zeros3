from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a=s.index('func (r *remoteStore) prefetch(')
b=s.index('// ---- persistent page cache',a)
f=s[a:b]
x='\tfor _, x := range merged {'
assert f.count(x)==1
f=f.replace(x,'''	r.prefetchWindows(key, size, merged)
}

func (r *remoteStore) prefetchWindows(key string, size int64, windows [][2]int64) {
	for _, x := range windows {''',1)
s=s[:a]+f+s[b:]
one('func (p *remotePlan) flush() {','''func (p *remotePlan) flush(whole bool) {
 if whole && remoteCacheBytes > 0 && remoteCacheBytes/2 >= remoteAheadBytes && len(p.ranges)>1 && p.prefetchBundles() {
  clear(p.ranges)
  return
 }''')
one('m.plan.flush()', 'm.plan.flush(m.rng.start == 0 && m.rng.end+1 == m.m.man.TotalLength)')
a='// ---- offload, recall and collection ------------------------------------------'
one(a,'''// remoteBundleWindows merges only the caller's chosen gap before rounding
// to the same cache pages used by prefetchWindows. It consumes its input.
func remoteBundleWindows(rs [][2]int64, size, gap int64) [][2]int64 {
 if len(rs)==0{return nil}
 slices.SortFunc(rs,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
 out:=rs[:0]
 lo,hi:=rs[0][0],rs[0][1]
 push:=func(){
  if a,b:=max(0,lo),min(size,hi);a<b{
   out=append(out,[2]int64{a/remotePageBytes*remotePageBytes,min(size, (1+(b-1)/remotePageBytes)*remotePageBytes)})
  }
 }
 for _,r:=range rs[1:]{
  if r[0]<=hi+gap{hi=max(hi,r[1])}else{push();lo,hi=r[0],r[1]}
 }
 push();return out
}

type remoteBundleReadKey struct{key,sha string;size int64}
type remoteBundleReadGroup struct{
 first *remoteBody
 packs int
 windows [][2]int64
}

// prefetchBundles groups per-pack windows only for a shared immutable remote
// object. Preserve the stock within-pack gap, but add no gaps between packs.
func(p *remotePlan) prefetchBundles()bool{
 willGroup:=false
 for b:=range p.ranges{if b.side.Offset!=0||b.side.Size!=b.side.ObjectSize{willGroup=true;break}}
 if !willGroup{return false}
 groups:=make(map[remoteBundleReadKey]*remoteBundleReadGroup)
 shared:=false
 var root string
 for b:=range p.ranges{
  if root==""{root=b.root}else if root!=b.root{return false}
  k:=remoteBundleReadKey{b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
  g:=groups[k]
  if g==nil{g=&remoteBundleReadGroup{first:b};groups[k]=g}
  g.packs++
  shared=shared||g.packs>1
 }
 if !shared{return false}
 st,err:=remoteStoreFor(root)
 if err!=nil||st.ahead.Load()!=0{return false}
 gap:=st.gapBytes()
 for b,rs:=range p.ranges{
  k:=remoteBundleReadKey{b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
  g:=groups[k]
  g.windows=append(g.windows,remoteBundleWindows(slices.Clone(rs),k.size,gap)...)
 }
 remaining:=remoteCacheBytes/2
 for k,g:=range groups{
  if g.packs>1{g.windows=remoteBundleWindows(g.windows,k.size,0)}
  for _,w:=range g.windows{
   remaining-=((w[1]-1)/remotePageBytes-w[0]/remotePageBytes+1)*remotePageBytes
   if remaining<0{return false}
  }
 }
 if st.ahead.Load()!=0{return false} // best effort; dispatch still enforces its budget
 for k,g:=range groups{
  st.noteObject(g.first.side)
  if g.packs==1{st.prefetch(k.key,k.size,p.ranges[g.first])}else{st.prefetchWindows(k.key,k.size,g.windows)}
 }
 return true
}

'''+a)
p.write_text(s)
