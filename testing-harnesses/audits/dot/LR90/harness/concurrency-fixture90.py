from pathlib import Path
import sys

src,dst=map(Path,sys.argv[1:])
s=src.read_text()
n=0
for name in ('winner','next'):
    look=f'len({name}.entries)'
    n+=s.count(look)
    s=s.replace(look,f'{name}.len90()')
assert n==3
dst.write_text(s)
