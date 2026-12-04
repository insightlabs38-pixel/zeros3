#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
i=src.index('func journalBlockHashes(')
j=src.index('// journalLastCRC',i)
fn=src[i:j]
changes={
 'copy(out, prior[:reuse])\n':'copy(out, prior[:reuse])\n\tif reuse == len(out) {\n\t\treturn out, nil\n\t}\n',
 'buf := make([]byte, 1<<20)':'buf := make([]byte, min(256<<10, to-int64(reuse)*block))'
}
for a,b in changes.items():
 assert fn.count(a)==1,a
 fn=fn.replace(a,b)
Path(sys.argv[2]).write_text(src[:i]+fn+src[j:])
