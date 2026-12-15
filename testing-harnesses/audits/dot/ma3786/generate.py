from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (st *exePclnState) step')
hi=s.index('// exeRIPForm',lo)
p=s[lo:hi]
def pc(x,y):
 global p
 assert p.count(x)==1,x
 p=p.replace(x,y,1)
pc('''		for k := range int64(3) {
			cell(buf[o+4*k:], st.off+4*k, int(k))
		}''','''		if cell!=nil {
			for k := range int64(3) {
				cell(buf[o+4*k:], st.off+4*k, int(k))
			}
		}''')
pc('''		cell(buf[o:], st.off, 0)
		cell(buf[o+4:], st.off+4, 1)''','''		if cell!=nil {
			cell(buf[o:], st.off, 0)
			cell(buf[o+4:], st.off+4, 1)
		}''')
pc('''	for i, c := range [6]int64{0, 4, 16, 20, 24, 32} {''','''	if cell==nil{return n,nil}
	for i, c := range [6]int64{0, 4, 16, 20, 24, 32} {''')
pc('''func (t *exeTables) restorePcln(ri int, buf []byte, st exePclnState, hi int64) error {
	r := t.regions[ri]''','''func (t *exeTables) restorePcln(ri int, buf []byte, st exePclnState, hi int64) error {
	return t.restorePclnChecked(ri,buf,st,hi,hi)
}
func (t *exeTables) restorePclnChecked(ri int,buf []byte,st exePclnState,decodeHi,checkHi int64) error {
	r := t.regions[ri]''')
pc('''	for st.off < hi {
		n, err := st.step(buf, base, r, dec)''','''	for st.off < checkHi {
		write:=dec
		if st.off>=decodeHi{write=nil;ma3786TailRows.Add(1)}
		n, err := st.step(buf, base, r, write)''')
s=s[:lo]+p+s[hi:]
lo=s.index('func (t *exeTables) readPcln(')
hi=s.index('// =============================================================================',lo)
p=s[lo:hi]
pc('''		if err := t.restorePcln(ri, buf, p, q); err != nil {''','''		decodeHi:=q
		if ma3786On && hi-lo<=16<<10 {decodeHi=min(hi,q)}
		if err := t.restorePclnChecked(ri,buf,p,decodeHi,q); err != nil {''')
b.write_text(s[:lo]+p+s[hi:])
