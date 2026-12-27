from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (t *exeTables) readRegion(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''		base := max(0, p-exeLookBack)
		buf := make([]byte, q-base)'''
b='''		base := max(0, p-exeLookBack)
		end := min(q, hi)
		// The longest candidate reads a ModRM byte, four displacement
		// bytes and four immediate bytes. Keep its complete lookahead.
		limit := min(q, end+8)
		buf := make([]byte, limit-base)'''
assert a in f
g=f.replace(a,b,1).replace('t.exeRestore(ri, buf, base, p, q)','t.exeRestore(ri, buf, base, p, end)',1)
i2=s.index('func exeReadRange(');j2=s.index('\n}\n',i2)+2
h=s[i2:j2].replace('func exeReadRange(', 'func stockExeReadRange2386(',1).replace('t.readRegion(', 't.stockReadRegion2386(',1)
Path(sys.argv[2]).write_text(s[:i]+g+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("io")\n'+f.replace('func (t *exeTables) readRegion(', 'func (t *exeTables) stockReadRegion2386(',1)+'\n'+h+'\n')
