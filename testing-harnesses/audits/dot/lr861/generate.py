from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
out='package main\nimport ("crypto/sha256";"encoding/binary";"fmt")\n'
for k in ('cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed','cdcMaskLookback'):
    m=re.search(r'^\s*(?:const\s+)?'+k+r'\s*=\s*([^\n/]+)',s,re.M)
    if k=='cdcGearSeed':
        m=re.search(r'^\s*cdcGearSeed\s*=\s*("[^"]+")',s,re.M)
    assert m,k
    out+=f'const {k}={m[1].strip()}\n'
a=s.index('var gearTable = buildGearTable()')
b=s.index('// cdcMaskLookback is',a)
Path(sys.argv[2]).write_text(out+s[a:b])
