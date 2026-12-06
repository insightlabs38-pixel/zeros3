#!/usr/bin/env python3
"""Use LR117's existing range parser on manifest-checked bytes; don't reread it."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func lr117IndexLoad(')
j=s.index('func TestLR117ActualPackedProofFailure(',i)
f=s[i:j]
a=f.index('if len(raw)')
f=f[:f.index('{')]+'''{
 var e error
 '''+f[a:]
f=f.replace('lr117IndexLoad(p lr117Pack)','ma180ParseCheckedIndex(p lr117Pack,raw []byte)')
print('package main\nimport("bytes";"crypto/sha256";"encoding/binary";"errors";"os";"sort")\n'+f)
