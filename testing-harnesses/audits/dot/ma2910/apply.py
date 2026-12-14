from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='func (s *Store) agCompact(regroup bool)'
assert s.count(k)==1
s=s.replace(k,'var ma2910Floor atomic.Int64\n\n'+k,1)
k='if g.frameBytes > 0 && g.live == g.frameBytes && !g.hasTomb {'
v='if g.frameBytes > 0 && g.live >= 0 && g.live <= g.frameBytes && !g.hasTomb && (g.live == g.frameBytes || g.frameBytes-g.live < ma2910Floor.Load()) {'
assert s.count(k)==1
Path(sys.argv[2]).write_text(s.replace(k,v,1))
