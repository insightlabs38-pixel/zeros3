from pathlib import Path
import sys
p=Path(sys.argv[1]);q=Path(sys.argv[2]).read_text();s=p.read_text()
a=s.index('func planWhole(');b=s.index('\ntype wholeFarEnt',a)
x=q.index('func ma2465Once(');y=q.index('\ntype wholeFarEnt',x)
p.write_text(s[:a]+q[x:y].replace('func ma2465Once(','func planWhole(',1)+s[b:])
