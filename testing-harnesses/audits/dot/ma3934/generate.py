from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index('func (p *metadataPageRows) append(')
end=s.index('func (p *metadataPageRows) encode(',start)
x='\tshared := 0\n\tfor shared < min(len(p.last), len(key)) && p.last[shared] == key[shared] {\n\t\tshared++\n\t}'
assert s[start:end].count(x)==1
b.write_text(s[:start]+s[start:end].replace(x,'\tshared := dwDcore_commonPrefix(p.last, key)')+s[end:])
