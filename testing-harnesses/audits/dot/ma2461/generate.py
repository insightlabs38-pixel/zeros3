from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func planWhole(');b=s.index('\ntype wholeFarEnt',a)
fn=s[a:b]
x='heap.Push(&far, wholeFarEnt{nu, c})'
assert fn.count(x)==2
f=fn.replace(x,'far.push(wholeFarEnt{nu, c})')
f=f.replace('heap.Pop(&far).(wholeFarEnt)','far.pop()')
assert f.count('far.push(')==2 and f.count('far.pop()')==1
# Place pruning at the one branch that can increase the heap without the
# eviction loop. Follow the insertion branch too, after budget eviction.
for old in ['far.push(wholeFarEnt{nu, c})\n\t\tcase tbl.lens[c] <= budget:', 'p.peak = max(p.peak, used)']:
 assert f.count(old)==1
 if old.startswith('far.push'):
  f=f.replace(old,'far.push(wholeFarEnt{nu, c})\n\t\t\tfar.prune(keptNext)\n\t\tcase tbl.lens[c] <= budget:')
 else:f=f.replace(old,old+'\n\t\t\tfar.prune(keptNext)')
helpers='''
func (f *wholeFar) push(e wholeFarEnt) {
	h := append(*f, e)
	i := len(h)-1
	for i>0 {
		parent := (i-1)/2
		if h[parent].next >= e.next {break}
		h[i] = h[parent]
		i = parent
	}
	h[i]=e
	*f=h
}

func (f *wholeFar) pop() wholeFarEnt {
	h := *f
	e, z := h[0],h[len(h)-1]
	h = h[:len(h)-1]
	if len(h)>0{
		i:=0
		for {
			l:=2*i+1
			if l>=len(h){break}
			if r:=l+1;r<len(h)&&h[r].next>h[l].next{l=r}
			if h[l].next<=z.next{break}
			h[i]=h[l]
			i=l
		}
		h[i]=z
	}
	*f=h
	return e
}

// There is one current future position per resident, even if nothing
// exceeds the byte budget. Rebuild only when stale entries dominate.
func (f *wholeFar) prune(next map[uint32]int32) {
	h:=*f
	if len(h)<=512||len(h)-len(next)<=len(next){return}
	n:=0
	for _, e:=range h{
		if next[e.c]==e.next{
			h[n]=e
			n++
		}
	}
	*f=h[:n]
	heap.Init(f)
}
'''
# Every enqueued future position is positive, so a missing map entry cannot
# match. No release/reassignment changes reads or victim order.
end=s.index('// wholePrefetch tells',b)
clean=s[:a]+f+s[b:end]+helpers+'\n'+s[end:]
Path(sys.argv[2]).write_text(clean)
# Only the test image gets a switch to the untouched incumbent.
sig='func planWhole(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) *wholePlan {'
assert clean.count(sig)==1
im=clean.replace(sig,'var ma2461Mode int\n\n'+sig+'\n\tif ma2461Mode != 2 { return ma2461Stock(tbl, ms, at, budget) }',1)
p.write_text(im)
Path(sys.argv[3]).write_text('package main\nimport ("cmp"; "container/heap"; "maps"; "math"; "slices")\n'+fn.replace('func planWhole(','func ma2461Stock(',1))
