import sys
from pathlib import Path
p=Path(__file__).resolve().parent.parent/sys.argv[1]
n=p.name
go=p/'src'/'zeros3.go'; s=go.read_text()
o='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
new='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		got, err := f.File.ReadAt(p, off)
		%sPackCalls.Add(1)
		%sPackBytes.Add(int64(got))
		return got, err
	}
'''%(n,n)
assert s.count(o)==1
go.write_text(s.replace(o,new))
