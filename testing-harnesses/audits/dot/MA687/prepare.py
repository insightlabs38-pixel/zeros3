from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (s *Store) AuthorityOptimize(')
b=s.index('const authorityMemo',a)
t=s[a:b]
find='runtime.ReadMemStats(&ms)'
assert t.count(find)==1
Path(argv[2]).write_text(s[:a]+t.replace(find,find+'\n\truntime.KeepAlive(g)')+s[b:])
