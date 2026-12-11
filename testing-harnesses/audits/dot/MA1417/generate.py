from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
i=s.index('func (r *rawSampler) saving(')
j=s.index('// benefit is',i)
t=s[i:j]
a="""	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	ends := make([]int64, len(es)) // cumulative live logical bytes
	var total int64
	for i, e := range es {
		total += int64(e.logical)
		ends[i] = total
	}
"""
b="""	var total int64
	kept := es[:0]
	for _,e := range es {
		if isPackDict(e.codec) || !r.live.has(e.sha) {continue}
		kept=append(kept,e)
		total+=int64(e.logical)
	}
	es=kept
"""
assert t.count(a)==1
t=t.replace(a,b,1)
a="""	for _, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		at := lo + rng.Int64N(max(1, hi-lo))
		i, _ := slices.BinarySearch(ends, at+1)
"""
b="""	var at [rawSampleStrata]int64
	var picked [rawSampleStrata]int
	for _, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		at[k] = lo + rng.Int64N(max(1, hi-lo))
	}
	// Sample positions in natural stratum order are nondecreasing. Resolve
	// them with one walk, then keep the original sample/codec order below.
	i, end := 0, int64(es[0].logical)
	for k,pos:=range at {
		for pos>=end {i++;end+=int64(es[i].logical)}
		picked[k]=i
	}
	for _, k := range rawSampleOrder {
		i := picked[k]
"""
assert t.count(a)==1
t=t.replace(a,b,1).replace(') saving(',') savingBatched(',1)
trace='data, err := r.st.readPackedH(e.sha, loc, &r.handles)'
insert='if r.ma1417Visit != nil { r.ma1417Visit(e.sha) }\n\t\t\t'+trace
base=s[i:j]
assert t.count(trace)==base.count(trace)==1
s=s[:i]+base.replace(trace,insert)+t.replace(trace,insert)+s[j:]
a='type rawSampler struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n ma1417Visit func([32]byte)',1)
(p/'src/zeros3.go').write_text(s)

