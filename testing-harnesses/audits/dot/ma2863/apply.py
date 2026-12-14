from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='func (rs *locRunSet) bind(files []packInventoryFile) (*packState, []packInventoryFile, error) {\n'
assert s.count(x)==1
s=s.replace(x,'''var ma2863Enabled atomic.Bool
var ma2863Hits atomic.Uint64

'''+x+'''	if ma2863Enabled.Load() && len(files)>=4096 && len(rs.man.Runs)>0 {
		ma2863Hits.Add(1)
		return rs.ma2857Bind(files,12)
	}
''',1)
Path(sys.argv[2]).write_text(s)
