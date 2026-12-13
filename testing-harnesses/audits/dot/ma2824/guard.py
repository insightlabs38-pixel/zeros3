#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='''	start:=0
	var curBytes int64'''
n='''	// The new slices all retain this backing array. If the caller made a
	// substantially oversized slice, give the plan one exact-sized copy.
	if ma2824Trim && cap(cands)-len(cands)>max(64,len(cands)/8) {
		tight:=make([]compactCandidate,len(cands))
		copy(tight,cands)
		cands=tight
	}
	start:=0
	var curBytes int64'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='var ma2820Views=os.Getenv("MA2820_MODE")=="views"'
n='''var ma2820Views=os.Getenv("MA2820_MODE")=="views" || ma2824Trim
var ma2824Trim=os.Getenv("MA2820_MODE")=="trim"'''
assert s.count(o)==1
Path(b).write_text(s.replace(o,n,1))
