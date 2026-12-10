from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('''func (w *repZSrevWriter) write(v uint32, n int) {
	if n == 0 {''','''var ma816Mode int
func (w *repZSrevWriter) write(v uint32,n int){w.ma816WriteWide(uint64(v),n)}
func (w *repZSrevWriter) ma816WriteWide(v uint64,n int) {
	if n == 0 {''')
needle='''	w.acc |= uint64(v) << uint(w.n)
	w.n += n
	for w.n >= 8 {'''
res='''	w.acc |= v << uint(w.n)
	w.n += n
	if ma816Mode&2!=0 && w.n>=24{
		var tmp [8]byte
		binary.LittleEndian.PutUint64(tmp[:],w.acc)
		k:=w.n>>3
		w.buf=append(w.buf,tmp[:k]...)
		w.acc>>=uint(k*8)
		w.n&=7
		return
	}
	for w.n >= 8 {'''
rep(needle,res)
old='''		w.write(t.ll-repZSllBase[c[repZSiLL]], int(repZSllBits[c[repZSiLL]]))
		w.write(t.ml-repZSmlBase[c[repZSiML]], int(repZSmlBits[c[repZSiML]]))
		w.write(t.of-1<<uint(c[repZSiOF]), c[repZSiOF])'''
new='''		l,n:=t.ll-repZSllBase[c[repZSiLL]],int(repZSllBits[c[repZSiLL]])
		m,q:=t.ml-repZSmlBase[c[repZSiML]],int(repZSmlBits[c[repZSiML]])
		o,p:=t.of-1<<uint(c[repZSiOF]),c[repZSiOF]
		if ma816Mode&1!=0 && n+q+p<=64-w.n{
			w.ma816WriteWide(uint64(l)|uint64(m)<<uint(n)|uint64(o)<<uint(n+q),n+q+p)
			return
		}
		w.write(l,n);w.write(m,q);w.write(o,p)'''
rep(old,new)
p.unlink();p.write_text(s)
