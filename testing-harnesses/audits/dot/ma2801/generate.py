from pathlib import Path
import sys
source,out=sys.argv[1:]
s=Path(source).read_text()
o='packWindowBytes = 128 << 10 // one kernel readahead unit'
n='packWindowBytes = 16 << 10 // limit speculative bytes per request window'
assert s.count(o)==1
Path(out).write_text(s.replace(o,n))
