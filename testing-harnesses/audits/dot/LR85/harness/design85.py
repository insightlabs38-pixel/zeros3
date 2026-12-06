#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a=src.index("func (s *Store) stageRecordsParallel(")
b=src.index("\n// publishPack verifies",a)
x=src[a:b]
old="""hi, bytes := lo, int64(0)
		for hi < len(batch) && hi-lo < stageWindowRecords"""
assert x.count(old)==1
x=x.replace(old,"""hi, bytes := lo, int64(0)
		recordLimit := stageWindowRecords
		if pause != nil && (stageLR85Mode == "fixed16" ||
			stageLR85Mode == "pressure16" && s.fg.n.Load() > 0) {
			recordLimit = 16
		}
		for hi < len(batch) && hi-lo < recordLimit""")
Path(sys.argv[2]).write_text(src[:a]+"""// Research harness switch; never set by production configuration.
var stageLR85Mode string

"""+x+src[b:])
