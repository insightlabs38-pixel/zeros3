from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n}\n',a)+3
v=s[a:b]
needle='noReuse := workers > 1 && len(p.reads) == len(p.seqR)'
assert v.count(needle)==1
v=v.replace(needle,'''noReuse := ma2733RingEnabled && workers > 1 && len(p.reads) == len(p.seqR)
	if ma2733Trace && noReuse {
		fmt.Fprintln(os.Stderr, "MA2733: ring window")
	}''')
i=s.rindex('// runWhole executes',0,a)
defs='''// Diagnostic-only switches for paired verification attribution.
var ma2733RingEnabled = os.Getenv("MA2733_RING") == "1"
var ma2733Trace = os.Getenv("MA2733_TRACE") == "1"

'''
Path(sys.argv[2]).write_text(s[:i]+defs+s[i:a]+v+s[b:])
