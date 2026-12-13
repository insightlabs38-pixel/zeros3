#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='''	borrowRaw := ma2825BorrowRaw && accept == nil && damaged == nil
	if ma2825Narrow {
		// Price only small all-raw files: no intra-stream buffer-boundary
		// refresh and no mix of borrowed and owned payload bytes.
		borrowRaw = borrowRaw && info.size <= 256<<10 && info.deflated == 0 && info.dicts == 0
	}'''
n='''	// A wholly buffered raw pack can be checked in its stream buffer.
	// Do not lend those bytes to a callback or change larger/coded scans.
	borrowRaw := accept == nil && damaged == nil && info.size <= 256<<10 && info.deflated == 0 && info.dicts == 0'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''var ma2825Narrow = os.Getenv("MA2822_MODE") == "narrow"
var ma2825BorrowRaw = ma2825Narrow || os.Getenv("MA2822_MODE") == "peek"
'''
assert s.count(o)==1
Path(b).write_text(s.replace(o,'',1))
