#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o="ma2849Needles: st.ma2849Needles,"
n="ma2849Needles: slices.Clip(st.ma2849Needles),"
assert s.count(o)==2
s=s.replace(o,n)
Path(b).write_text(s)
