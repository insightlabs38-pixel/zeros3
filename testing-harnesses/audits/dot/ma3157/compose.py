#!/usr/bin/env python3
import hashlib
import json
from pathlib import Path
import re
import sys

owner, dest = map(Path,sys.argv[1:3])
s=owner.read_bytes()
def blob(data):
    return hashlib.sha1(f"blob {len(data)}\x00".encode()+data).hexdigest()
assert blob(s)=="f116e8feb7e5f94ae39034b7d017d6f2b774aee7"
base=s.decode().splitlines(keepends=True)
names={
 "3122":"persisted-point-history-projection",
 "3126":"typed-describe-dispatch",
 "3134":"checked-history-roots",
 "3141":"bounded-repair-inventory",
 "3145":"repeat-cdc-pricing",
 "3146":"release-warm-plan-scratch",
}
pins=json.loads(Path("recovery-pack-audit/queue-inputs.json").read_text())["inputs"]
changes=[]
marker=re.compile(r"^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@")
stamp=re.compile(r'^\s*(?:const rgProducerSource = "[0-9a-f]{64}"|\x27[A-Z]\x27: "[0-9a-f]*",)\s*$')
toc=re.compile(r"^// +\d+ +")
for stage,name in names.items():
    p=Path(f"ma{stage}/sealed-df9596-{name}.patch")
    raw=p.read_bytes()
    assert blob(raw)==pins[str(p)]["blob"],p
    lines=raw.decode().splitlines(keepends=True)
    assert lines[:2]==["--- a/zeros3.go\n","+++ b/zeros3.go\n"]
    i=2
    n_edits=0
    while i<len(lines):
        m=marker.match(lines[i])
        assert m,lines[i]
        start=int(m[1])-1
        end=start+int(m[2] or "1")
        expected_new=int(m[4] or "1")
        i+=1
        body=[]
        while i<len(lines) and not lines[i].startswith("@@"):
            line=lines[i]
            assert line[:1] in (" ","+","-")
            body.append(line);i+=1
        assert [v[1:] for v in body if v[0]!="+"]==base[start:end],(stage,start)
        assert sum(v[0]!="-" for v in body)==expected_new,(stage,start)
        mutated=[v[1:] for v in body if v[0]!=" "]
        if end<=200 and all(toc.match(v) for v in mutated):
            continue
        if all(stamp.match(v) for v in mutated):
            assert start>100000
            continue
        cur=start
        run=None
        for line in body+[" \n"]:
            if line[0]==" ":
                if run is not None:
                    changes.append((run[0],cur,run[1],stage));n_edits+=1
                    run=None
                cur+=1
            else:
                if run is None:run=(cur,[])
                if line[0]=="+":run[1].append(line[1:])
                else:cur+=1
    assert n_edits>0,stage
    print(f"MA3157 component={stage} exact_semantic_spans={n_edits}")
changes.sort(key=lambda item:(item[0],item[1]))
cursor=0
prev=None
parts=[]
for lo,hi,new,stage in changes:
    assert cursor<=lo and prev!=lo,("semantic overlap",stage,lo+1)
    parts.extend((base[cursor:lo],new))
    prev=lo
    cursor=hi
parts.append(base[cursor:])
dest.write_text("".join(line for xs in parts for line in xs))
print(f"MA3157 exact components={len(names)} merged_semantic_spans={len(changes)} unsealed={blob(dest.read_bytes())}")
