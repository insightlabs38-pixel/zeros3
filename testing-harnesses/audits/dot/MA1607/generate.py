from pathlib import Path
r=Path(__file__).resolve().parent
f=r.parent/'ma1605'/'generate.py'
exec(compile(f.read_text(),str(f),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
x='''type multipartReadScratch struct {
	want int64'''
assert s.count(x)==1
s=s.replace(x,'''var ma1607Direct bool
var ma1607Writes atomic.Int64
type multipartReadScratch struct {
	want int64
	caller []byte''')
x='''	s.loose=slices.Grow(s.loose[:0],n+1)[:n+1]
	got,err:=io.ReadFull(f,s.loose)
	f.Close()
	if got==n && err==io.ErrUnexpectedEOF {return s.loose[:n:n],nil}'''
y='''	buf:=s.caller
	if len(buf)<n+1 {
		s.loose=slices.Grow(s.loose[:0],n+1)[:n+1]
		buf=s.loose
	}
	got,err:=io.ReadFull(f,buf[:n+1])
	f.Close()
	if got==n && err==io.ErrUnexpectedEOF {return buf[:n:n],nil}'''
assert s.count(x)==1
s=s.replace(x,y)
x='''			scratch.decoded=slices.Grow(scratch.decoded[:0],int(loc.logical))
			dst=scratch.decoded'''
y='''			if len(scratch.caller)>=int(loc.logical) {
				dst=scratch.caller[:int(loc.logical):int(loc.logical)]
			}else{
				scratch.decoded=slices.Grow(scratch.decoded[:0],int(loc.logical))
				dst=scratch.decoded
			}'''
assert s.count(x)==1
s=s.replace(x,y)
a=s.index('func (m *multipartReader) Read(')
b=s.index('// buildManifestV1FromRefs',a)
f=s[a:b]
x='''		m.scratch.want=ref.Length
		data,err:=m.s.casReadScratch(sum,nil,m.h,&m.scratch)'''
assert f.count(x)==1
f=f.replace(x,'''		m.scratch.want=ref.Length
		if ma1607Direct {m.scratch.caller=p}
		data,err:=m.s.casReadScratch(sum,nil,m.h,&m.scratch)
		m.scratch.caller=nil''')
x='''		fireTestHook(hookMultipartSourcePayload)
		m.cur = data'''
assert f.count(x)==1
f=f.replace(x,'''		fireTestHook(hookMultipartSourcePayload)
		if ma1607Direct && len(data)>0 && len(p)>=len(data) && &data[0]==&p[0] {
			ma1607Writes.Add(1)
			return len(data),nil
		}
		m.cur = data''')
p.write_text(s[:a]+f+s[b:])
