from pathlib import Path
import sys,subprocess
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2207/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (r *remoteStore) prefetch(');z=s.index('// ---- persistent page cache',a);q=s[a:z]
sig='func (r *remoteStore) prefetch(key string, size int64, ranges [][2]int64) {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
 r.ma2208Prefetch(key,size,ranges,-1)
}

func (r *remoteStore) ma2208Prefetch(key string,size int64,ranges [][2]int64,gap int64){''')
q=q.replace('gap := r.gapBytes()','if gap<0 {gap=r.gapBytes()}')
s=s[:a]+q+s[z:]
a=s.index('var ma2207Merge');z=s.index('// ---- offload, recall',a);q=s[a:z]
q=q.replace('var ma2207Merge atomic.Bool','var ma2208Mode atomic.Int32')
q=q.replace('if ma2207Merge.Load() && len(p.ranges)>1 {','mode:=ma2208Mode.Load()\n if mode!=0 && len(p.ranges)>1 {')
q=q.replace('ranges [][2]int64}', 'ranges [][2]int64; count int}')
q=q.replace('''k:=object{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
   g,ok:=seen[k]''','''k:=object{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
   if mode>=2 {
    // Preserve the ordinary grouping within one stub before bridging different stubs.
    if st,err:=remoteStoreFor(b.root);err==nil { ranges=ma2208Normal(ranges,st.gapBytes()) }
   }
   g,ok:=seen[k]''')
q=q.replace('g=group{b,ranges}','g=group{body:b,ranges:ranges}').replace('seen[k]=g','g.count++\n   seen[k]=g')
needle='st.prefetch(b.side.Key,b.side.ObjectSize,g.ranges)'
assert q.count(needle)==1
q=q.replace(needle,'''gap:=int64(-1)
    if mode>=2&&g.count>1 {
     gap=0
     if mode==3 {gap=remotePageBytes}
     if mode==4 {gap=4*remotePageBytes}
     // The wire requests already round out to cache pages.
     for i,v:=range g.ranges {g.ranges[i]=[2]int64{v[0]/remotePageBytes*remotePageBytes,(v[1]+remotePageBytes-1)/remotePageBytes*remotePageBytes}}
    }
    st.ma2208Prefetch(b.side.Key,b.side.ObjectSize,g.ranges,gap)''')
extra='''func ma2208Normal(ranges [][2]int64,gap int64)[][2]int64 {
 if len(ranges)<2 {return ranges}
 slices.SortFunc(ranges,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
 out:=ranges[:1]
 for _,r:=range ranges[1:] {
  x:=&out[len(out)-1]
  if r[0]<=x[1]+gap {x[1]=max(x[1],r[1])}else{out=append(out,r)}
 }
 return out
}

'''
p.write_text(s[:a]+extra+q+s[z:])
