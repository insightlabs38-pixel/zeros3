from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agScan(');b=s.index('// agOpenGroup indexes',a)
x=s[a:b].replace('func agScan(b []byte, seq uint64, from int64)', 'func ma2901Scan(b []byte, seq uint64, from int64, scratch []agEnt)',1)
k='\toff := from'
assert x.count(k)==1
x=x.replace(k,'\tents=scratch[:0]\n'+k,1)
Path(sys.argv[2]).write_text(s[:b]+x+s[b:])
