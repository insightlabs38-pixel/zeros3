#!/usr/bin/env python3
import hashlib,pathlib,sys
rows=sys.argv[1]; group=sys.argv[2]; roots=[pathlib.Path(x) for x in sys.argv[3:]]
out=[]
for l in pathlib.Path(rows).read_text().splitlines():
    lane,name,sha=l.split('\t')
    if lane!=group:continue
    matches=[r/name for r in roots if (r/name).is_file() and hashlib.sha256((r/name).read_bytes()).hexdigest()==sha]
    assert matches,(name,sha)
    out.append(str(matches[0]))
assert out,group
print(':'.join(out))
