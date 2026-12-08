from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
x='''		if m.offset <= m.rng.end {
			m.pr = newPackRunReader(st, m.s.packTrace, &m.s.fds)'''
y='''		if m.cc == nil || m.offset <= m.rng.end {
			m.pr = newPackRunReader(st, m.s.packTrace, &m.s.fds)'''
assert s.count(x)==1
Path(argv[2]).write_text(s.replace(x,y))
