from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) prefetch(key')
b=s.index('// ---- persistent page cache',a)
t=s[a:b]
x='''	slices.SortFunc(ranges, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })
	gap := r.gapBytes()
	merged := ranges[:1]'''
assert t.count(x)==1
t=t.replace(x,'''	r.prefetchRanges(key,size,mergeRemoteRanges(ranges,r.gapBytes()))
}

func mergeRemoteRanges(ranges [][2]int64,gap int64) [][2]int64{
	if len(ranges)==0{return nil}
	slices.SortFunc(ranges, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })
	merged := ranges[:1]''')
x='\tfor _, x := range merged {'
assert t.count(x)==1
t=t.replace(x,'''	return merged
}

func (r *remoteStore) prefetchRanges(key string,size int64,merged [][2]int64){
	for _, x := range merged {''')
s=s[:a]+t+s[b:]
a=s.index('func (p *remotePlan) flush()')
b=s.index('// ---- offload, recall',a)
s=s[:a]+'''// bundlePrefetchKey identifies one verified remote object, not one stub.
type bundlePrefetchKey struct {
	root,key,digest string
	size int64
}

// prefetchBundleWhole coalesces only pages already covered by each
// original member plan. It does not bridge new gaps between members.
func (p *remotePlan) prefetchBundleWhole() {
	groups:=make(map[bundlePrefetchKey][]*remoteBody)
	for b:=range p.ranges{
		k:=bundlePrefetchKey{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
		groups[k]=append(groups[k],b)
	}
	for _,bodies:=range groups{
		if len(bodies)<2{continue}
		b:=bodies[0]
		st,err:=remoteStoreFor(b.root)
		if err!=nil{continue}
		var pages [][2]int64
		gap:=st.gapBytes()
		for _,m:=range bodies{
			for _,x:=range mergeRemoteRanges(slices.Clone(p.ranges[m]),gap){
				lo,hi:=max(x[0],0),min(b.side.ObjectSize,x[1])
				if lo<hi{
					lo=lo/remotePageBytes*remotePageBytes
					hi=min(b.side.ObjectSize,((hi-1)/remotePageBytes+1)*remotePageBytes)
					pages=append(pages,[2]int64{lo,hi})
				}
			}
		}
		if len(pages)==0{continue}
		pages=mergeRemoteRanges(pages,0)
		var charged int64
		for _,x:=range pages{charged+=((x[1]-1)/remotePageBytes-x[0]/remotePageBytes+1)*remotePageBytes}
		// A whole combined plan that does not currently fit can still
		// use the original separate member admission below.
		if charged>remoteCacheBytes/2-st.ahead.Load(){continue}
		st.noteObject(b.side)
		st.prefetchRanges(b.side.Key,b.side.ObjectSize,pages)
		for _,m:=range bodies{delete(p.ranges,m)}
	}
}

func (p *remotePlan) flush(whole bool) {
	if whole&&len(p.ranges)>1&&remoteCacheBytes>0{
		p.prefetchBundleWhole()
	}
	for b,rs:=range p.ranges {
		if st, err := remoteStoreFor(b.root); err == nil {
			st.noteObject(b.side)
			st.prefetch(b.side.Key, b.side.ObjectSize, rs)
		}
		delete(p.ranges,b)
	}
}

'''+s[b:]
x='\tm.plan.flush()'
assert s.count(x)==1
s=s.replace(x,'\tm.plan.flush(m.rng.start==0&&m.rng.end==m.m.man.TotalLength-1)')
p.write_text(s)
