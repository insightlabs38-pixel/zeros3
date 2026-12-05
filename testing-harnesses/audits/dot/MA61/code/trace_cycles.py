"""Measure contraction depths without changing prices, scheduling or output."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a,b=s.index("func rgEdmonds("),s.index("// emulateLocal")
z=s[a:b]
key="			return ids"
assert z.count(key)==1
z=z.replace(key,"			ma61Cycles(n, len(edges), len(levels))\n"+key)
dst.write_text(s[:a]+z+s[b:])
