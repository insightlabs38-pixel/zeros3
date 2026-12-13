from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("// Diagnostic switches keep the lookup counter")
b=s.index("func (st *packState) ma2783AppendLevel",a)
s=s[:a]+s[b:]
x="""	if ma2783Count {
		ma2783Levels.Add(1)
	}
"""
assert s.count(x)==1
s=s.replace(x,"")
s=s.replace("!ma2783Lazy || len(st.levels) < 2","len(st.levels) < 2")
s=s.replace("ma2783ReadLocs","readLocs").replace("ma2783AppendLevel","appendLevelLocs")
assert "ma2783" not in s
Path(sys.argv[2]).write_text(s)
