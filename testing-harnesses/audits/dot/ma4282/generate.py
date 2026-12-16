from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x='if off >= 0 && n > 0 && off <= c.Rep.Size && n <= c.Rep.Size-off && (off != 0 || n != c.Rep.Size) {'
assert s.count(x)==1
b.write_text(s.replace(x,x.replace('if ','if ma4282Scoped.Load() && ',1)))
