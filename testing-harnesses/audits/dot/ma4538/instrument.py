from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (st *packState) dictFor(')
j=s.index('// readNativeDict',i)
x=s[i:j]
needle='\t\tvar err error\n'
assert x.count(needle)==1
x=x.replace(needle,'\t\tif ma4538Observe!=nil{ma4538Observe(k)}\n'+needle)
s=s[:i]+'var ma4538Observe func(packDictKey)\n\n'+x+s[j:]
b.write_text(s)
