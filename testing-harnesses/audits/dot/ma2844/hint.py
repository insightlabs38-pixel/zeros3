#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='''	if d.seen == nil {
		d.seen = make(map[[32]byte]struct{}, 2*d.hits)
	}
	if ma2843Mode == "trim"'''
n='''	if ma2843Mode == "hint" {
		want:=2*d.hits
		if d.ma2843Peak>=512 && 8*want<d.ma2843Peak {
			d.seen=nil
			d.ma2843Peak=0
		}
		d.ma2843Peak=max(d.ma2843Peak,want)
	}
	if d.seen == nil {
		d.seen = make(map[[32]byte]struct{}, 2*d.hits)
	}
	if ma2843Mode == "trim"'''
assert s.count(o)==1
Path(b).write_text(s.replace(o,n,1))
