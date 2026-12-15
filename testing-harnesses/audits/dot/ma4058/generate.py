from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x="elems := max(1, repModelWindow/w)"
assert s.count(x)==1
s=s.replace(x,"elems := max(1, ma4058Window/w)")
b.write_text(s)
