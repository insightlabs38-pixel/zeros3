from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
x='func (f *reconFamily) layoutAs(mode int, cluster int64) [][32]byte {'
assert s.count(x)==1
h=c.read_text().split('func (f *reconFamily) ma3872Cross',1)[0].replace('ma3872Layout','layoutWideNumeric')
s=s.replace(x,h+x+'''
    if len(f.order)>=4096 {
       if out,ok:=f.layoutWideNumeric(mode,cluster);ok{return out}
    }
''')
b.write_text(s)
