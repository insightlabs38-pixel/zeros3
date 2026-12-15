from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func exeReadRange(')
hi=s.index('// =============================================================================',lo)
p=s[lo:hi]
def once(x,y):
 global p
 assert p.count(x)==1,x
 p=p.replace(x,y)
once('end := off + n\n\tcopyRaw', '''return ma3800ReadRange(t, body, off, n, w, ma3800Reuse)
}

type ma3800Scratch struct { b []byte }
func (s *ma3800Scratch) get(n int64) []byte {
 if s==nil{return make([]byte,n)}
 if int64(cap(s.b))<n{s.b=make([]byte,n)}
 return s.b[:n]
}
func ma3800ReadRange(t *exeTables,body io.ReaderAt,off,n int64,w io.Writer,reuse bool) error {
 var scratch *ma3800Scratch
 if reuse { scratch = &ma3800Scratch{} }
 end := off + n
 copyRaw''')
for n in ('k','whi-wlo','q-base','q-p.off'):
 once('buf := make([]byte, '+n+')','buf := scratch.get('+n+')')
once('t.readRegion(ri, body, lo, hi, w)','t.ma3800ReadRegion(ri, body, lo, hi, w, scratch)')
x='func (t *exeTables) readRegion(ri int, body io.ReaderAt, lo, hi int64, w io.Writer) error {'
once(x,x+'''
 return t.ma3800ReadRegion(ri,body,lo,hi,w,nil)
}
func (t *exeTables) ma3800ReadRegion(ri int, body io.ReaderAt, lo, hi int64, w io.Writer, scratch *ma3800Scratch) error {''')
once('t.readPcln(ri, body, lo, hi, w)','t.ma3800ReadPcln(ri, body, lo, hi, w, scratch)')
x='func (t *exeTables) readPcln(ri int, body io.ReaderAt, lo, hi int64, w io.Writer) error {'
once(x,x+'''
 return t.ma3800ReadPcln(ri,body,lo,hi,w,nil)
}
func (t *exeTables) ma3800ReadPcln(ri int, body io.ReaderAt, lo, hi int64, w io.Writer,scratch *ma3800Scratch) error {''')
b.write_text(s[:lo]+p+s[hi:])
