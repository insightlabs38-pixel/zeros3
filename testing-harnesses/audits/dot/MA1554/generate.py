from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
g=r.parent/'ma1553'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
s=p.read_text()
a=s.index('func (r *remoteStore) prefetch(key')
b=s.index('// ---- persistent page cache',a)
t=s[a:b]
x='''	gap := r.gapBytes()
	merged := ranges[:1]
	for _, x := range ranges[1:] {
		if m := &merged[len(merged)-1]; x[0] <= m[1]+gap {
			m[1] = max(m[1], x[1])
		} else {
			merged = append(merged, x)
		}
	}
	for _, x := range merged {'''
assert t.count(x)==1
y='''	r.ma1554PrefetchGap(key,size,ranges,r.gapBytes())
}

func ma1554MergeRanges(ranges [][2]int64,gap int64) [][2]int64{
	if len(ranges)==0 {return nil}
	slices.SortFunc(ranges, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })
	merged := ranges[:1]
	for _, x := range ranges[1:] {
		if m := &merged[len(merged)-1]; x[0] <= m[1]+gap {
			m[1] = max(m[1], x[1])
		} else {
			merged = append(merged, x)
		}
	}
	return merged
}

func (r *remoteStore) ma1554PrefetchGap(key string,size int64,ranges [][2]int64,gap int64) {
	for _, x := range ma1554MergeRanges(ranges,gap) {'''
t=t.replace('\tslices.SortFunc(ranges, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })\n','',1)
t=t.replace(x,y)
s=s[:a]+t+s[b:]
a=s.index('type remotePlan struct {')
s=s[:a]+s[a:].replace('type remotePlan struct {','type remotePlan struct {\n\tma1554Whole bool',1)
a=s.index('func (p *remotePlan) flush()')
b=s.index('// ---- offload, recall',a)
s=s[:a]+'''func (p *remotePlan) flush() {
	ma1553Original+=len(p.ranges)
	if ma1553Merge && p.ma1554Whole && len(p.ranges)>1 {
		groups:=make(map[ma1553Key][]*remoteBody)
		for b:=range p.ranges {
			k:=ma1553Key{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
			groups[k]=append(groups[k],b)
		}
		for _,bodies:=range groups {
			if len(bodies)<2 {continue}
			b:=bodies[0]
			st,err:=remoteStoreFor(b.root)
			if err!=nil {continue}
			var rs [][2]int64
			gap:=st.gapBytes()
			for _,m:=range bodies {
				part:=ma1554MergeRanges(slices.Clone(p.ranges[m]),gap)
				for _,x:=range part {
					lo,hi:=max(x[0],0),min(b.side.ObjectSize,x[1])
					if lo<hi {
						lo=lo/remotePageBytes*remotePageBytes
						hi=min(b.side.ObjectSize,((hi-1)/remotePageBytes+1)*remotePageBytes)
						rs=append(rs,[2]int64{lo,hi})
					}
				}
			}
			if len(rs)==0 {continue}
			rs=ma1554MergeRanges(rs,0)
			var charged int64
			for _,x:=range rs{charged+=((x[1]-1)/remotePageBytes-x[0]/remotePageBytes+1)*remotePageBytes}
			if remoteCacheBytes<=0||charged>remoteCacheBytes/2-st.ahead.Load(){continue}
			ma1553Physical++
			st.noteObject(b.side)
			st.ma1554PrefetchGap(b.side.Key,b.side.ObjectSize,rs,0)
			for _,b:=range bodies{delete(p.ranges,b)}
		}
	}
	ma1553Physical+=len(p.ranges)
	for b,rs:=range p.ranges{
		if st,err:=remoteStoreFor(b.root);err==nil{
			st.noteObject(b.side)
			st.prefetch(b.side.Key,b.side.ObjectSize,rs)
		}
		delete(p.ranges,b)
	}
}

'''+s[b:]
x='\tm.plan.flush()'
assert s.count(x)==1
s=s.replace(x,'\tm.plan.ma1554Whole = m.rng.start==0 && m.rng.end==m.m.man.TotalLength-1\n'+x)
p.write_text(s)
