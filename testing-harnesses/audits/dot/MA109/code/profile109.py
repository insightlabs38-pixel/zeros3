from pathlib import Path
import sys
src,dst=sys.argv[1:];s=Path(src).read_text()
a=s.index('func (k *repDXwalker) debugInfo(');z=s.index('\n// Port source',a)
f=s[a:z];needle='\n\t\tswitch op := c.u8(); {'
assert f.count(needle)==1
f=f.replace(needle,'''
		op := c.u8()
		if ma109Op!=nil && c.err==nil{ma109Op(op)}
		switch {''',1)
s=s[:a]+f+s[z:]
a=s.index('func (k *repDXwalker) encValue(');z=s.index('\n// Port source',a)
f=s[a:z];needle='\n\tt, arg := hb&0x1f, int64(hb>>5)';assert f.count(needle)==1
f=f.replace(needle,needle+'\n\tif ma109Value!=nil {ma109Value(t,arg)}',1)
Path(dst).write_text(s[:a]+f+s[z:]+'''
var ma109Op func(uint32)
var ma109Value func(uint32,int64)
''')
