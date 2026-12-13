#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
lo=s.index('func planPackBatches(')
hi=s.index('\n}\n',lo)+3
stock=s[lo:hi].replace('func planPackBatches(', 'func ma2820PlanCopies(',1)
new='''func planPackBatches(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {
	if !ma2820Views {
		return ma2820PlanCopies(cands,target,min)
	}
	start:=0
	var curBytes int64
	for i:=range cands {
		curBytes+=cands[i].size+packRecordHeaderSize
		if curBytes>=target {
			end:=i+1
			batches=append(batches,cands[start:end:end])
			start,curBytes=end,0
		}
	}
	n:=len(cands)
	switch {
	case start==n:
	case curBytes>=min:
		batches=append(batches,cands[start:n:n])
	case len(batches)>0:
		i:=len(batches)-1
		lo:=start-len(batches[i])
		batches[i]=cands[lo:n:n]
	default:
		deferred=cands[:n:n]
	}
	return batches,deferred
}

var ma2820Views=os.Getenv("MA2820_MODE")=="views"
'''
Path(b).write_text(s[:lo]+new+'\n'+stock+s[hi:])
