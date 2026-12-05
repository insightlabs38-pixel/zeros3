"""Add a test-only forced collection policy and per-candidate measurements."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a,b=s.index('func (g *rgGraph) windowedOpts'),s.index('// repOpts builds')
q=s[a:b]
old="defer func() { tclose() }()"
assert q.count(old)==1
q=q.replace(old,"""ran59 := false
	defer func() {
		tclose()
		if ma59WindowTrim == "target" && ran59 { debug.FreeOSMemory() }
	}()""")
old="bclose()\n\t\t\t\tdebug.FreeOSMemory()"
assert q.count(old)==1
q=q.replace(old,"""bclose()
			if ma59WindowTrim == "stock" { debug.FreeOSMemory() }
			ran59 = true
			ma59WindowSample()""")
dst.write_text(s[:a]+q+s[b:])
