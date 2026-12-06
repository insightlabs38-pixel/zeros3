#!/usr/bin/env python3
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
a=s.index('type packCompressor struct')
b=s.index('// packDict is',a)
c=s.index('func newPackCompressor()')
d=s.index('// trainPackDict',c)
q=s[a:b]+s[c:d]
for f in ('packCompressor','newPackCompressor','lzrcWorthTrying'):
    q=re.sub(r'\b'+f+r'\b',f+'Stock122',q)
Path(sys.argv[2]).write_text('package main\n\nimport ("compress/flate";"crypto/sha256";"encoding/binary";"io";"math";"slices")\n'+q.replace('"bytes";',''))
