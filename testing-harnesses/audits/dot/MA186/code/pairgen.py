#!/usr/bin/env python3
"""Reproduce the signed GET same-process control for the targeted mixed fixture."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='if r.tight && inflate != 0 && cap(r.arena) > inflate {'
assert s.count(a)==1
s=s.replace(a,a[:-1]+'&& ma186BenchmarkCopy.Load() {',1)
i=s.index('func (r *packRunReader) read(')
print(s[:i]+'var ma186BenchmarkCopy atomic.Bool\n\n'+s[i:])
