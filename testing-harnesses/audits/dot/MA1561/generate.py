from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (s *Store) casReadSpan(')
b=s.index('// casReadWin is',a)
t=s[a:b]
q='''func (s *Store) casReadSpan(sum [32]byte, logical, off, n int64, w *packWindows) (data []byte, at int64, whole bool, err error) {
	if !s.chunkRetired(sum) {'''
assert t.count(q)==1
t=t.replace(q,'''func (s *Store) casReadSpan(sum [32]byte, logical, off, n int64, w *packWindows) (data []byte, at int64, whole bool, err error) {
	return s.ma1561ReadSpan(sum,logical,off,n,w,false)
}

func (s *Store) ma1561ReadSpan(sum [32]byte, logical, off, n int64, w *packWindows, exact bool) (data []byte, at int64, whole bool, err error) {
	if !s.chunkRetired(sum) {''')
t=t.replace('s.packTrace, w, &s.fds)','s.packTrace, w, &s.fds, exact)')
s=s[:a]+t+s[b:]
a=s.index('func (st *packState) readPackedSpan(')
b=s.index('\nfunc ',a+1)
t=s[a:b]
t=t.replace('fds *packFDCache)', 'fds *packFDCache, exact ...bool)')
t=t.replace('b, off, n, tr)', 'b, off, n, tr, exact...)')
s=s[:a]+t+s[b:]
a=s.index('func (st *packState) readRemoteSpan(')
b=s.index('// remotePlan collects',a)
t=s[a:b]
t=t.replace('tr *packTrace)', 'tr *packTrace, exact ...bool)')
x='\t\tout := make([]byte, hi-lo)'
assert t.count(x)==1
t=t.replace(x,'''		var out []byte
		project:=len(exact)!=0 && exact[0] && hi-lo<=16<<10 && end-off<=4096
		if project {
			ma1561Projects.Add(1)
			buf:=ma1561RawScratch.Get().(*[]byte)
			defer ma1561RawScratch.Put(buf)
			out=(*buf)[:hi-lo]
		} else {
			out=make([]byte,hi-lo)
		}''')
x='\t\treturn out, lo, nil'
assert t.count(x)==1
t=t.replace(x,'''		if project {
			return append([]byte(nil),out[off-lo:end-lo]...),off,nil
		}
		return out, lo, nil''')
s=s[:a]+'''var ma1561Narrow bool
var ma1561Projects atomic.Int64
var ma1561RawScratch = sync.Pool{New:func()any{
	buf:=make([]byte,16<<10)
	return &buf
}}
'''+t+s[b:]
x='m.s.casReadSpan(sum, length, lo, hi-lo, nil)'
assert s.count(x)==1
p.write_text(s.replace(x,'m.s.ma1561ReadSpan(sum, length, lo, hi-lo, nil, ma1561Narrow)'))
