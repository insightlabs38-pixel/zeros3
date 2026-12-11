from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
x='func (m *manifestReader) prefetchRemote(i int) {'
assert s.count(x)==1
s=s.replace(x,'''var ma1574Mode int
func (m *manifestReader) prefetchRemote(i int) {
	if ma1574Mode==1{return}''')
x='''			if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok && (lo > 0 || hi < length) {'''
assert s.count(x)==1
s=s.replace(x,'''			var off,end int64
			var ok bool
			if ma1574Mode!=2||lo>0||hi<length{
				off,end,ok=m.pr.st.remoteSpanRange(loc,b,lo,hi)
			}
			if ok && (lo > 0 || hi < length) {''')
p.write_text(s)
