from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (b *repBuilder) modelBase(')
j=s.index('zero [32]byte',i)+len('zero [32]byte')
s=s[:j]+ '\n if ma4166NoBase.Load() {return nil,zero,false}\n'+s[j:]
b.write_text(s)
