from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (b *remoteBody) readIndex(');j=s.index('// spanReadable',i)
x=s[i:j];p='\tf, err := os.Open(path)'
assert x.count(p)==1
x=x.replace(p,'\tif ma4544Observed!=nil{ma4544Observed(k)}\n'+p)
b.write_text(s[:i]+'var ma4544Observed func(remoteReadIndexKey)\n\n'+x+s[j:])
