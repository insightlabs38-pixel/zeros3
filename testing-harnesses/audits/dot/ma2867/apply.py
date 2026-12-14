from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
p='if locRunFenceWorth(files,runs) {'
assert s.count(p)==1
s=s.replace(p,'if ma2867Allow.Load() && locRunFenceWorth(files,runs) {',1)
a=s.index('func (rs *locRunSet) bind(files')
s=s[:a]+'var ma2867Allow atomic.Bool\n\n'+s[a:]
Path(sys.argv[2]).write_text(s)
