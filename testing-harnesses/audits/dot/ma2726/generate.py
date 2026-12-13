from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func planPackBatches(');b=s.index('\n}\n',a)+3
v=s[a:b]
Path(sys.argv[3]).write_text('package main\n\n'+v.replace('func planPackBatches(','func ma2726StockBatches('))
new='''func planPackBatches(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {
	// Batches are views into the caller's finalized candidate order.
	// Cap views at their end so append cannot run into a neighbor.
	var start, previous int
	var curBytes int64
	for i := range cands {
		curBytes += cands[i].size + packRecordHeaderSize
		if curBytes >= target {
			end := i+1
			batches = append(batches, cands[start:end:end])
			previous, start, curBytes = start, end, 0
		}
	}
	end:=len(cands)
	switch {
	case start==end:
	case curBytes>=min:
		batches=append(batches,cands[start:end:end])
	case len(batches)>0:
		batches[len(batches)-1]=cands[previous:end:end]
	default:
		deferred=cands[start:end:end]
	}
	return batches,deferred
}'''
s=s[:a]+new+s[b:]
a=s.index('func (s *Store) carryLivePacksOnce(')
b=s.index('read := func(sum [32]byte)',a)
carry=s[a:b]
old="""		req := required[t]
		var tneed []compactCandidate"""
assert carry.count(old)==1
carry=carry.replace(old,"""		req := required[t]
		// All readers finish their probe before the loop compacts this
		// tier's candidates forward. The original view is then unused.
		tneed := req[:0]""")
Path(sys.argv[2]).write_text(s[:a]+carry+s[b:])
