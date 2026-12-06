from pathlib import Path
import sys
src,inc,dst=sys.argv[1:]
s=Path(src).read_text()
z=s.index('type repIXRefSpool struct {')
a=s.index('func (s *repIXRefSpool) Append(',z)
b=s.index('\n// Port source: zeros3-z3/idxref/window.go',a)
header=s[z:a]
old='header      [14]byte'
assert header.count(old)==1
header=header.replace(old,'header [32]byte\n\tjoined [64]byte\n\treadLast int64')
Path(dst).write_text(s[:z]+header+Path(inc).read_text()+s[b:])
