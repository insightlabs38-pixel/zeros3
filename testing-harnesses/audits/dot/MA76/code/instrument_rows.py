#!/usr/bin/env python3
"""Instrument just the benchmark copy; do not apply to native code."""
import sys
from pathlib import Path
src = Path(sys.argv[1]).read_text()
a = src.index("func (e *ncNumcore_encoder) quantCounts(")
b = src.index("// quantPrior",a)
section=src[a:b]
old="if ncQcoreQuantize(encoded, q, input[mode][lo*cols:hi*cols]"
if section.count(old)!=1:
    raise RuntimeError("uncertain producer call")
section=section.replace(old,"ma76QRows += hi-lo\n\t\t\t"+old)
src=src[:a]+"var ma76QRows int64\n\n"+section+src[b:]
Path(sys.argv[2]).write_text(src)
