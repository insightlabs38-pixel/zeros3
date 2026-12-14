#!/usr/bin/env python3
from pathlib import Path
import sys
owner, transform, candidate, harness = map(Path,sys.argv[1:5])
# Reuse the pinned, unmodified MA3143 source transform.
argv=sys.argv[:]
sys.argv=[str(transform),str(owner),str(candidate)]
exec(compile(transform.read_text(),str(transform),"exec"),{})
sys.argv=argv
parts=[]
for label,p in (("stock",owner),("trial",candidate)):
    s=p.read_text()
    a=s.index("func (s *Store) repairScrubReport(")
    b=s.index("func (p packInventoryFile) scrubID()",a)
    v=s[a:b]
    v=v.replace("repairScrubReport(",f"ma3155_{label}_report(",1)
    assert v.count("repairScrubPack(")==2
    v=v.replace("repairScrubPack(",f"ma3155_{label}_pack(")
    if label=="stock":
        anchor="cache[e.sha] = data"
        assert v.count(anchor)==1
        v=v.replace(anchor,anchor+"\nma3155Observe(cache)",1)
    else:
        anchor="cached, keep:=cache.take(digest,e.sha)"
        assert v.count(anchor)==1
        v=v.replace(anchor,anchor+"\nma3155Observe(cache.data)",1)
        anchor="if keep { cache.data[e.sha] = data }"
        assert v.count(anchor)==1
        v=v.replace(anchor,anchor+"\nma3155Observe(cache.data)",1)
    parts.append(v)
harness.write_text('package main\nimport ("context";"encoding/hex";"errors";"fmt";"io";"maps";"os";"path/filepath";"slices")\n'+"\n".join(parts))
