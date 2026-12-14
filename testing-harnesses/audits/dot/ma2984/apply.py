from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func (s *Store) looseList(")
j=s.index("\n",i)
assert s[j-1]=="{"
s=s[:j]+"""
	if ma2984Switch.Load() {
		prev:=ma2978FastPaths.Swap(ma2984Arm.Load()==1)
		defer ma2978FastPaths.Store(prev)
	}
"""+s[j:]
i=s.index("func (s *Store) looseList(")
s=s[:i]+"""var ma2984Arm atomic.Int64
var ma2984Switch atomic.Bool

"""+s[i:]
Path(sys.argv[2]).write_text(s)
