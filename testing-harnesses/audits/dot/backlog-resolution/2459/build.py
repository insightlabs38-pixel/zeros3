from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='e.cost = int64(len(x.table))*8 + int64(cap(b))'
b='e.cost = int64(cap(x.table)+cap(x.bloom))*8 + int64(cap(b))'
assert s.count(a)==1
p.write_text(s.replace(a,b))
