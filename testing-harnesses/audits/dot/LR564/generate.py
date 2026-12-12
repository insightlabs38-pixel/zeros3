from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='func (f *packFile) ReadAt(p []byte, off int64) (int, error) {\n\tif f.body == nil {\n\t\treturn f.File.ReadAt(p, off)'
assert s.count(o)==1
n='''// Test-only logical file-boundary counters, not kernel/device traces.
var lr564PackCalls,lr564PackBytes atomic.Int64

func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		n,err:=f.File.ReadAt(p,off)
		lr564PackCalls.Add(1)
		lr564PackBytes.Add(int64(n))
		return n,err'''
p.write_text(s.replace(o,n))
