from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('var ma2456Coalesce atomic.Bool')
s=s[:a]+'''var ma2458GroupCalls atomic.Uint64

'''+s[a:]
x='func ma2456FlushObjectRuns(p *remotePlan) {'
assert s.count(x)==1
s=s.replace(x,x+'\n\tma2458GroupCalls.Add(1)')
p.write_text(s)
