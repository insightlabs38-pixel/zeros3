#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
line='\tlookup153 func([32]byte) (chunkWant, bool)'
assert s.count(line)==1
pos=s.index('\n',s.index(line))
s=s[:pos]+'\n\teach153 func(func(string, chunkWant)) // experimental summary hook only'+s[pos:]
start=s.index('func (s *Store) summarizeTargets(')
end=s.index('// rebalance converges',start)
f=s[start:end]
a='\tfor sha, w := range tg.want {'
assert f.count(a)==1 and f.endswith('\t}\n}\n\n')
f=f.replace(a,'\tvisit := func(sha string, w chunkWant) {')
f=f[:-len('}\n\n')]+'''	if tg.each153 != nil {
		tg.each153(visit)
	} else {
		for sha, w := range tg.want {
			visit(sha, w)
		}
	}
}

'''
dst.write_text(s[:start]+f+s[end:])
