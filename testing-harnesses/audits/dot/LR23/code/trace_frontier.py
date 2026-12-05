#!/usr/bin/env python3
"""Extend only the test-only instrumented source from the frozen trace mode."""
from pathlib import Path
import sys
src,out=sys.argv[1:];s=Path(src).read_text()
old='work++ // cannot beat the best so far (zlib\'s quick reject)'
assert s.count(old)==1
s=s.replace(old,old+'\n\t\t\t\tlr23ObsFrontier++')
old='''		if prof.Frontier && lmax >= prof.HashLen && lmax < capLen && plain[at+lmax] != plain[pos+lmax] {
			work++
			continue'''
assert s.count(old)==1
s=s.replace(old,old.replace('work++','work++\n\t\t\tlr23ObsFrontier++'))
assert s.count("lr23ObsExact++")==1
s=s.replace("lr23ObsExact++","lr23ObsExact++\n\t\tif n < 8 { lr23ObsExactShort++ }")
s+='\nvar lr23ObsFrontier, lr23ObsExactShort int64\n'
Path(out).write_text(s)
