#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='var ma2849Use = os.Getenv("MA2849_MODE")=="column"\n'
assert s.count(o)==1
s=s.replace(o,'',1)
o='if ma2849Use && len(needles)>0&&len(needles)==len(st.packs){'
assert s.count(o)==1
s=s.replace(o,'''known := len(needles)>0 && len(needles)==len(st.packs)
	if known {''',1)
o='if ma2849Use && len(next.packs)>=4096 {'
assert s.count(o)==1
s=s.replace(o,'''// Do not build a missing column merely to add an open segment:
	// sealing its in-place descriptor can immediately invalidate it.
	if len(next.packs)>=4096 && (!info.open || known) {''',1)
s=s.replace('ma2849Needles','packNeedles').replace('ma2849Needle','packNameNeedle')
o='packNeedles []uint64'
assert s.count(o)==1
s=s.replace(o,'''// Optional duplicate prefilter. A new generation keeps the column
	// only when its descriptor order/IDs still match.
	packNeedles []uint64''',1)
assert 'ma2849' not in s
Path(b).write_text(s)
