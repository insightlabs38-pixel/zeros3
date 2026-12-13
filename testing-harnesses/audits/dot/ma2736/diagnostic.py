from pathlib import Path
import sys
stock,s=map(lambda p:Path(p).read_text(),sys.argv[1:3])
def get(src,p):
 a=src.index(p)
 b=src.index('\n}\n',a)+3
 return a,b,src[a:b]
raw='func (r *rawSampler) savingOf('
plan='func planPackBatches('
_,_,oldsav=get(stock,raw)
_,_,oldplan=get(stock,plan)
a,b,new=get(s,raw)
needle='indices, total := rawSampleIndices(es, r.live, sealedPackKey(u.tier, u.ID))'
assert new.count(needle)==1
new=new.replace(needle,'''if ma2736Which == "old" || ma2736Which == "batch" {
		return r.ma2736StockSavingOf(u, es, limit)
	}
	seed := sealedPackKey(u.tier, u.ID)
	var indices [rawSampleStrata]int
	var total int64
	if ma2736Which == "hybrid" && len(es) <= 64 {
		indices, total = ma2736SmallSampleIndices(es, r.live, seed)
	} else {
		indices, total = rawSampleIndices(es, r.live, seed)
	}''')
needle='''func ma2736SmallSampleIndices(es []packEntry, live *liveSet, seed uint64) (indices [rawSampleStrata]int,total int64) {
	var ends [64]int64
	for i := range es {
		e := &es[i]
		if e.logical != 0 && !isPackDict(e.codec) && live.has(e.sha) {
			total += int64(e.logical)
		}
		ends[i] = total
	}
	if total == 0 {
		return
	}
	rng := rand.New(rand.NewPCG(seed, uint64(total)))
	for i, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		at := lo + rng.Int64N(max(1, hi-lo))
		indices[i], _ = slices.BinarySearch(ends[:len(es)], at+1)
	}
	return
}
'''
s=s[:a]+new+'\n'+oldsav.replace('savingOf(','ma2736StockSavingOf(',1)+'\n'+needle+s[b:]
a,b,new=get(s,plan)
i=new.index(' {\n')+3
new=new[:i]+'''	if !ma2736Batch {
		return ma2736StockPlan(cands, target, min)
	}
'''+new[i:]
s=s[:a]+new+'\n'+oldplan.replace('planPackBatches(','ma2736StockPlan(',1)+s[b:]
needle='tneed := req[:0]'
assert s.count(needle)==1
s=s.replace(needle,'''var tneed []compactCandidate
		if ma2736Batch {
			tneed = req[:0]
		}''')
i=s.index('// rawSampleIndices maps')
s=s[:i]+'''// MA2736 experiment only: all arms run in the same test executable.
var ma2736Which = os.Getenv("MA2736_ARM")
var ma2736Batch = ma2736Which == "batch" || ma2736Which == "both" || ma2736Which == "hybrid"

'''+s[i:]
Path(sys.argv[3]).write_text(s)
