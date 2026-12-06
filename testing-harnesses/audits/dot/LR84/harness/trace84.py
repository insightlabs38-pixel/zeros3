from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (w *packWriter) startAsync()')
b=s.index('\nfunc (w *packWriter) firstErr()',a)
x=s[a:b]
old='''\t\t\t\tif _, err := w.f.Write(b.b[:b.n]); err != nil {
\t\t\t\t\tw.setErr(err)
\t\t\t\t}
'''
assert x.count(old)==1
x=x.replace(old,'''\t\t\t\tstarted:=time.Now()
'''+old+'''\t\t\t\tstage84("write",b.n,time.Since(started))
''')
old='\t\t\tw.body.Write(b.b[:b.n])'
assert x.count(old)==1
x=x.replace(old,'''\t\t\tstarted:=time.Now()
'''+old+'''\n\t\t\tstage84("hash",b.n,time.Since(started))''')
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
