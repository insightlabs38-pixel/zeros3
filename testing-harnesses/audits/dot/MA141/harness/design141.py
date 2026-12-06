#!/usr/bin/env python3
"""Produce exclusive ownership controls without changing records or proof."""
from pathlib import Path
import sys
d=Path(sys.argv[1]).read_text()
variant=sys.argv[3]
assert variant in ("views","filter","split","all","safe")
if variant in ("views","all","safe"):
    a=d.index("func planPackBatches(")
    b=d.index("\n// compactStore",a)
    d=d[:a]+'''// planPackBatches returns read-only views of contiguous candidate runs.
// Callers must not mutate cands until the returned plan has been consumed.
func planPackBatches(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {
	var lo int
	var curBytes int64
	for i, c := range cands {
		curBytes += c.size + packRecordHeaderSize
		if curBytes >= target {
			hi := i+1
			batches = append(batches, cands[lo:hi:hi])
			lo, curBytes = hi, 0
		}
	}
	end := len(cands)
	switch {
	case lo == end:
	case curBytes >= min:
		batches = append(batches, cands[lo:end:end])
	case len(batches) > 0:
		last := len(batches)-1
		start := lo-len(batches[last])
		batches[last] = cands[start:end:end]
	default:
		deferred = cands[lo:end:end]
	}
	return batches, deferred
}
'''+d[b:]
a=d.index("func (s *Store) carryLivePacksOnce(")
b=d.index("\nfunc repackStore(",a)
x=d[a:b]
def rep(old,new):
    global x
    assert x.count(old)==1,old
    x=x.replace(old,new,1)
if variant in ("filter","all","safe"):
    rep("\n\t\tvar tneed []compactCandidate","")
    rep("\n\t\tfor i, c := range req {\n\t\t\tif !haveCopy[i] {",'''
		// Copy probes have all joined. Dense carry can compact the input
		// in place; sparse carry uses a small independent backing array.
		missing := 0
		for _, copied := range haveCopy {
			if !copied { missing++ }
		}
		var tneed []compactCandidate
		if missing > 0 {
			if missing >= len(req)-len(req)/4 {
				tneed = req[:0]
			} else {
				tneed = make([]compactCandidate, 0, missing)
			}
		}
		for i, c := range req {
			if !haveCopy[i] {''')
if variant in ("split","all","safe"):
    a0=x.index("		groups := [][]compactCandidate{tneed}")
    b0=x.index("\n\t\tvar batches",a0)
    x=x[:a0]+'''		groups := [][]compactCandidate{tneed}
		if t == tierCold && live.anyManifests() && len(tneed)>1 {
			data, meta := splitColdCarry(tneed, live)
			if len(meta)>0 {
				groups = [][]compactCandidate{data,meta}
			}
		}'''+x[b0:]
    x='''
// splitColdCarry returns rows unchanged and no second group when every row
// has the same kind. A mixed group keeps data first and each kind stable.
func splitColdCarry(rows []compactCandidate, live *liveSet) (data, meta []compactCandidate) {
	if len(rows)<2 {return rows,nil}
	firstMeta := live.hasManifest(rows[0].sum)
	k:=1
	for k<len(rows) && live.hasManifest(rows[k].sum)==firstMeta {k++}
	if k==len(rows) {return rows,nil}
	buf:=make([]compactCandidate,len(rows))
	i,j:=0,len(rows)
	if firstMeta {
		for n:=0;n<k;n++ { j--;buf[j]=rows[n] }
		buf[i]=rows[k];i++
	} else {
		i=copy(buf,rows[:k]);j--;buf[j]=rows[k]
	}
	for _,c:=range rows[k+1:]{
		if live.hasManifest(c.sum){ j--;buf[j]=c } else { buf[i]=c;i++ }
	}
	slices.Reverse(buf[j:])
	return buf[:i:i],buf[j:len(buf):len(buf)]
}

'''+x
if variant=="safe":
    x=x.replace("missing >= len(req)-len(req)/4","missing == len(req)")
    x=x.replace("Dense carry can compact the input\n", "A full carry can reuse the input\n").replace("in place; sparse carry uses a small independent backing array.","as-is; partial carry uses an exact-sized independent backing array.")
d=d[:a]+x+d[b:]
Path(sys.argv[2]).write_text(d)
