from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr-sqlite-fanout/src/zeros3.go').read_text().replace('lrSQLiteFan','ma991Fan')
assert s.count('ma991Fan.Load()')==1
a='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
assert s.count(a)==1
s=s.replace(a,'''func (f *packFile) ReadAt(p []byte,off int64)(int,error) {
 if f.body==nil {
  n,e:=f.File.ReadAt(p,off);ma991PackCalls.Add(1);ma991PackBytes.Add(int64(n));return n,e
 }
''')
(p/'src'/'zeros3.go').write_text(s)
