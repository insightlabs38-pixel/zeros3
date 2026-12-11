from pathlib import Path
r=Path(__file__).resolve().parent
f=r.parent/'ma1596'/'generate.py'
exec(compile(f.read_text(),str(f),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
a=s.index('type pipeTask struct {')
b=s.index('// manifestReader yields',a)
t=s[a:b]
t='var ma1597Mode int\nvar ma1597ReadInline atomic.Int64\ntype ma1598Short struct{r packRunReader; out [4][]byte; errs [4]error}\n'+t
x='''	pr       *packRunReader // owns data's backing buffers until released'''
assert t.count(x)==1
t=t.replace(x,x+'''
	short *ma1598Short''')
x='''	pr := newPackRunReader(p.plan.pr.st, p.s.packTrace, &p.s.fds)
	t.pr = pr
	t.data, t.errs = pr.read(t.sums, t.locs)'''
assert t.count(x)==1
t=t.replace(x,'''	var pr *packRunReader
	if ma1597Mode!=0 && len(t.locs)<=4 {
		ma1597ReadInline.Add(1)
		if t.short==nil {t.short=new(ma1598Short)}
		t.short.r=packRunReader{st:p.plan.pr.st,trace:p.s.packTrace,fds:&p.s.fds,fPack:-1}
		pr=&t.short.r
		t.data,t.errs=pr.ma1597ReadInto(t.sums,t.locs,t.short.out[:0],t.short.errs[:0])
	} else {
		pr=newPackRunReader(p.plan.pr.st,p.s.packTrace,&p.s.fds)
		t.data,t.errs=pr.read(t.sums,t.locs)
	}
	t.pr=pr''')
x='''	p.inflight -= t.bytes
	// The ordered'''
assert t.count(x)==1
t=t.replace(x,'''	if t.short!=nil {clear(t.short.out[:]);clear(t.short.errs[:])}
	p.inflight -= t.bytes
	// The ordered''')
s=s[:a]+t+s[b:]
x='''func (r *packRunReader) read(sums [][32]byte, locs []packLoc) (out [][]byte, errs []error) {
	n := len(locs)
	out, errs = make([][]byte, n), make([]error, n)'''
assert s.count(x)==1
y='''func (r *packRunReader) read(sums [][32]byte,locs []packLoc)([][]byte,[]error){
	return r.ma1597ReadInto(sums,locs,nil,nil)
}
func (r *packRunReader) ma1597ReadInto(sums [][32]byte, locs []packLoc, out [][]byte, errs []error) ([][]byte, []error) {
	n := len(locs)
	if out==nil||cap(out)<n {out=make([][]byte,n)} else {out=out[:n];clear(out)}
	if errs==nil||cap(errs)<n {errs=make([]error,n)} else {errs=errs[:n];clear(errs)}'''
p.write_text(s.replace(x,y))
