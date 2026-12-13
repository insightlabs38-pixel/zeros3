#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='ma2849Needles []uint64'
assert s.count(o)==1
s=s.replace(o,o+'\n\tma2852Closed int',1)
o='var ma2849Use = os.Getenv("MA2849_MODE")=="column"'
n='''var ma2852Mode = os.Getenv("MA2849_MODE")
var ma2849Use = ma2852Mode=="column" || ma2852Mode=="no-open" || ma2852Mode=="heat"'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''	if ma2849Use && len(next.packs)>=4096 {'''
n='''	next.ma2852Closed = st.ma2852Closed
	if !info.open {next.ma2852Closed++}
	build := ma2849Use && len(next.packs)>=4096
	known := len(needles)>0 && len(needles)==len(st.packs)
	if !known && (ma2852Mode=="no-open" || ma2852Mode=="heat") {
		build=build&&!info.open
	}
	if !known && ma2852Mode=="heat" {build=build&&next.ma2852Closed>=16}
	if build {'''
assert s.count(o)==1
s=s.replace(o,n,1)
Path(b).write_text(s)
