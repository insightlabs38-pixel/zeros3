#!/usr/bin/env python3
"""Rebase the DF91 audit body, preserving DF93's successful inventory handoff."""
from pathlib import Path
import subprocess,sys
owner,patch,oldsealed,target=map(Path,sys.argv[1:])
parts=patch.read_text().splitlines(keepends=True)
hunks=[]
for p in parts[2:]:
    if p.startswith("@@ "):
        hunks.append([])
    hunks[-1].append(p)
assert len(hunks)==48
def relevant(i, text):
    h="".join(hunks[i-1])
    assert text in h, (i,text)
relevant(1,"CLI dispatch, HTTP server/startup, and main")
relevant(10,"func (s *Store) newAuthReachCtx")
relevant(19,"// BEGIN rgProducerSource")
tmp=target.with_suffix(".body.go")
tmp.write_bytes(owner.read_bytes())
blob="".join(parts[:2]+[l for i,h in enumerate(hunks,1) if i not in (1,10,19) for l in h])
p=subprocess.run(["patch","--batch","--fuzz=0",str(tmp)],input=blob,text=True,check=True)
prefix="type authReachCtx struct"
suffix="// load caches the pending record; completed nodes use their checked size and depth instead."
a=tmp.read_text()
b=oldsealed.read_text()
i,j=a.index(prefix),a.index(suffix,a.index(prefix))
original=a[i:j]
assert original.count("res.authListed = list")==1
k,l=b.index("type authReachDone struct"),b.index(suffix,b.index("type authReachDone struct"))
w=b[k:l]
x="""		if err != nil {
			res.addIssue("invalid", "bodies", err.Error())
		}
"""
assert w.count(x)==1 and "res.authListed" not in w
w=w.replace(x,"""		if err != nil {
			res.addIssue("invalid", "bodies", err.Error())
		} else {
			res.authListed = list
		}
""",1)
target.write_text(a[:i]+w+a[j:])
tmp.unlink()
