"""Apply buildvcs=false only to the scratch fixture build, not the tested engine."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='exec.Command("go", "build", "-trimpath", "-ldflags=-w", "-o", bin, ".")'
b='exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-w", "-o", bin, ".")'
assert s.count(a)==1
q=p.with_name(p.name+'.new')
q.write_text(s.replace(a,b))
q.replace(p) # do not alter related hard-linked source tests
