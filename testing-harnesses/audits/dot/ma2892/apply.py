from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='// apply makes frames the latest of their contents (caller holds mu for writing).'
assert s.count(k)==1
s=s.replace(k,'var ma2892UniqueOlder atomic.Bool\n\n'+k,1)
k='\t\t\tx.older[e.sha] = append(x.older[e.sha], prev.seq)'
assert s.count(k)==1
s=s.replace(k,'''			older := x.older[e.sha]
			if !ma2892UniqueOlder.Load() || len(older)==0 || older[len(older)-1]!=prev.seq{
				x.older[e.sha]=append(older,prev.seq)
			}''',1)
Path(sys.argv[2]).write_text(s)
