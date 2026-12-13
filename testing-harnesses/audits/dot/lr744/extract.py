from pathlib import Path
import sys,re
a,b=map(Path,sys.argv[1:])
src=a.read_text()
s='package main\nimport "encoding/json"\n'
for name in ('nativeBatchEnvelope','nativeBatchItem','syncChunkDescriptor','syncObjectDescriptor'):
    m=re.search(r'(?m)^type '+name+r'(?:\[[^\]\n]+\])? struct \{\n.*?^\}',src,re.S|re.M)
    assert m is not None,name
    s+=m[0]+'\n'
b.write_text(s)
