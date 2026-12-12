"""Test-only cold small-sketch pool on the qualified multichain implementation."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func authSketchAt(")
b=s.index("func authSketchAddBelowCutoff(",a)
v=s[a:b]
alt=v.replace("func authSketchAt(","func ma1915SmallSketch(")
assert alt.count("authSketchBufs")==2
alt=alt.replace("authSketchBufs","ma1915SmallPool")
line=v.index("\n")
v=v[:line]+"""
 if ma1915Mode!=0 && size<=64<<10{return ma1915SmallSketch(r,size,k)}
"""+v[line:]
s=s[:a]+"""var ma1915Mode int
var ma1915SmallPool=sync.Pool{New:func()any{b:=make([]byte,64<<10);return &b}}

"""+v+alt+s[b:]
p.write_text(s)
