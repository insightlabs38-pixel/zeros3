#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a="type tierTargets struct{ want map[string]chunkWant }"
assert s.count(a)==1
s=s.replace(a,'''type tierTargets struct {
	want map[string]chunkWant
	lookup153 func([32]byte) (chunkWant, bool) // experimental native test hook only
}''')
a="func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {"
assert s.count(a)==1
s=s.replace(a,a+"""
	if tt.lookup153 != nil { return tt.lookup153(sum) }""")
dst.write_text(s)
