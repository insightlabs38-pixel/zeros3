#!/usr/bin/env python3
"""Apply to the trace-instrumented LR87 experiment, never the primary source."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("type lr87Slot struct {"); b=s.index("// readPackedH",a)
x=s[a:b]
x='var lr87Force atomic.Int64\nvar lr87HandleRequests atomic.Int64\nvar lr87HandleOpens atomic.Int64\n\n'+x
needle="func (h *packHandles) open(st *packState, pack int32) (*packFile, error) {"
assert x.count(needle)==1
x=x.replace(needle,needle+'''
    if tier142Tracing.Load() {lr87HandleRequests.Add(1)}
    if h.lr87Capacity==0 {h.lr87Capacity=int(lr87Force.Load())}
''')
needle="openPack(st.packs[pack].path)"
assert x.count(needle)==2
x=x.replace("f, err := "+needle,"if tier142Tracing.Load() {lr87HandleOpens.Add(1)}\n f, err := "+needle)
x=x.replace("f, e := "+needle,"if tier142Tracing.Load() {lr87HandleOpens.Add(1)}\n f, e := "+needle)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
