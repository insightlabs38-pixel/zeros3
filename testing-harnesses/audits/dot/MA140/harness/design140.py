#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
variant=sys.argv[3]
assert variant in ("count","byte")
a=s.index("func (s *Store) stageRecordsParallel(")
b=s.index("\n// publishPack verifies",a)
x=s[a:b]
before='''	windowEnd := func(lo int) int {
		hi, bytes := lo, int64(0)
		for hi < len(batch) && hi-lo < stageWindowRecords && (hi == lo || bytes+batch[hi].size <= stageWindowBytes) {'''
assert x.count(before)==1
z='''	recordLimit, byteLimit := stageWindowRecords, int64(stageWindowBytes)
	if pause != nil && s.backgroundYield == "adaptive" {
		// Once assembly starts, the foreground gate cannot interrupt a
		// prepared window. Limit the work between opportunities to yield.
		recordLimit = 16
'''
if variant=="byte":
    z+='		byteLimit = 2 << 20\n'
z+='''	}
	windowEnd := func(lo int) int {
		hi, bytes := lo, int64(0)
		for hi < len(batch) && hi-lo < recordLimit && (hi == lo || bytes+batch[hi].size <= byteLimit) {'''
x=x.replace(before,z)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
