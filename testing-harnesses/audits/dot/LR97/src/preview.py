#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) loadNamespaceGeneration(')
s=s[:a]+'var namespaceProofs197 atomic.Int64\n\n'+s[a:]
old='parallel := len(g.meta.Obj.Off)+len(g.meta.Hist.Off) >= 8 && runtime.GOMAXPROCS(0) > 1'
assert s.count(old)==1
s=s.replace(old,'''active:=namespaceProofs197.Add(1)
			defer namespaceProofs197.Add(-1)
			parallel := len(g.meta.Obj.Off)+len(g.meta.Hist.Off) >= 8 && runtime.GOMAXPROCS(0) > 1 && active<=int64(max(1,runtime.GOMAXPROCS(0)/2))''')
sys.stdout.write(s)
