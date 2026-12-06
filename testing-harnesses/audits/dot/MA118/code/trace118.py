"""Instrument disposable native CLR String identity lookups."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text()
w="func (c *repCLCtx) strAt(off uint32) []byte {"
assert s.count(w)==1
s=s.replace(w,w+"""
	if ma118Trace != nil { ma118Trace(c, off) }""",1)
b.write_text(s)
