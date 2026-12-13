from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (r *rawSampler) savingOf('); b=s.index('\n}\n',a)+3
v=s[a:b]
Path(sys.argv[3]).write_text('package main\n\nimport("math/rand/v2";"slices")\n\n'+v.replace('func (r *rawSampler) savingOf(', 'func (r *rawSampler) ma2721StockSaving('))
x=v.index('\tes = slices.DeleteFunc')
y=v.index('\n\tgot :=',x)
v=v[:x]+'''	indices, total := rawSampleIndices(es, r.live, sealedPackKey(u.tier, u.ID))
	if total == 0 {
		return 0, nil
	}'''+v[y:]
x=v.index('\trng := rand.New')
y=v.index('\n\t\tf, ok := got[i]',x)
v=v[:x]+'''	for _, i := range indices {'''+v[y:]
helper='''// rawSampleIndices maps the original seeded byte strata to entries without
// copying or compacting the entries or keeping one offset per record.
// Groups with no sampled bytes are not visited on the second pass.
func rawSampleIndices(es []packEntry, live *liveSet, seed uint64) (indices [rawSampleStrata]int, total int64) {
	const block = 128
	count := (len(es)+block-1)/block
	var ends []int64
	var marked []uint64
	for b := range count {
		for i := b*block; i<min(len(es),(b+1)*block); i++ {
			e:= &es[i]
			if e.logical != 0 && !isPackDict(e.codec) && live.has(e.sha) {
				if ends == nil {
					ends = make([]int64, count)
					marked = make([]uint64, (len(es)+63)/64)
				}
				total += int64(e.logical)
				marked[i/64] |= uint64(1) << (i%64)
			}
		}
		if ends != nil { ends[b] = total }
	}
	if total == 0 { return }
	type point struct { at int64; order int }
	var points [rawSampleStrata]point
	rng := rand.New(rand.NewPCG(seed,uint64(total)))
	for i,k := range rawSampleOrder {
		lo,hi := int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
		points[i]=point{lo+rng.Int64N(max(1,hi-lo)),i}
	}
	slices.SortFunc(points[:],func(a,b point) int { return cmp.Compare(a.at,b.at) })
	for p := 0; p < len(points); {
		b, _ := slices.BinarySearch(ends, points[p].at+1)
		var end int64
		if b > 0 { end = ends[b-1] }
		for j := b*block; j<min(len(es),(b+1)*block) && p < len(points) && points[p].at < ends[b]; j++ {
			if marked[j/64] & (uint64(1) << (j%64)) == 0 { continue }
			end += int64(es[j].logical)
			for p < len(points) && points[p].at < end {
				indices[points[p].order]=j
				p++
			}
		}
	}
	return
}

'''
i=s.rindex('// savingOf is saving',0,a)
Path(sys.argv[2]).write_text(s[:i]+helper+s[i:a]+v+s[b:])
