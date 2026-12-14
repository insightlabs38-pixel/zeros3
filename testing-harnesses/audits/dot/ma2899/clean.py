from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='var ma2893Scratch atomic.Bool\nvar ma2893Victims atomic.Uint64\n\n'
assert s.count(k)==1
s=s.replace(k,'',1)
k='reuse := ma2893Scratch.Load() && g.end > 0'
assert s.count(k)==1
s=s.replace(k,'reuse := g.sealed && g.end > 0',1)
k='\n\t\t\tma2893Victims.Add(1)'
assert s.count(k)==1
s=s.replace(k,'',1)
assert 'ma2893' not in s
Path(sys.argv[2]).write_text(s)
