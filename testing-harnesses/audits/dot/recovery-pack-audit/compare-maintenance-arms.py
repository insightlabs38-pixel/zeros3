#!/usr/bin/env python3
"""Check exact native maintenance receipts and return paired ratios (never run engines)."""
from argparse import ArgumentParser
from collections import defaultdict
import json
from pathlib import Path
import re
from statistics import median

STUDIES = {
    "2930": (["all-live", "partial"], ["stock", "regroup", "both"], 216),
    "2932": (["history"], ["stock", "no-live"], 96),
    "2933": (["partial-raw", "partial-compressed"], ["stock", "sources", "classified", "both"], 288),
    "2934": (["partial-raw", "partial-blocked"], ["stock", "initial", "final", "both"], 288),
    "2935": (["dense", "mixed", "lean"], ["stock", "sorted", "fenced"], 324),
    "2936": (["history", "unrelated"], ["stock", "no-live", "crc-only"], 360),
    "2937": ([f"{n}/{kind}" for n in (256,8192) for kind in ("closure","copy-restore")], ["stock", "bare"], 88),
    "2939": (["dense", "mixed", "lean"], ["stock", "merged", "path", "both"], 432),
    "2944": (["dense", "mixed", "lean"], ["stock", "summary"], 240),
    "2945": (["compact", "many-piece"], ["0", "1", "2"], 480),
    "2949": (["compact", "many-piece"], ["stock", "scratch"], 96),
}
p=ArgumentParser(description=__doc__)
p.add_argument("study",choices=STUDIES);p.add_argument("log",type=Path)
a=p.parse_args()
lanes,arms,sign=STUDIES[a.study]
rows=defaultdict(dict);proof=[];physical=defaultdict(dict)
n_pairs=5 if a.study=="2945" else 7
control=arms[0]
lines=a.log.read_text().splitlines()
assert "PASS" in lines and any(re.match(r"^ok\s+zeros3\b",x) for x in lines), "native test must pass"
for line in lines:
    match=re.search(r"(?:^|\s)MA"+a.study+r" (.*)",line)
    if not match:continue
    msg=match.group(1)
    d=dict(re.findall(r"(\w[\w-]*)=([\w.-]+)",msg))
    if "signed" in d and msg.startswith(("complete ", "exact ")):
        proof.append(int(d["signed"]))
    if msg.startswith("ext4 "):
        k=d["arm"]
        assert k not in physical[d["lane"]]
        physical[d["lane"]][k]={p:int(d[p]) for p in ("initial","peak_extra","final","group_syncs","dir_syncs")}
        continue
    if "arm" not in d or "pair" not in d: continue
    lane=d["lane"]
    if a.study=="2937":lane=d["files"]+"/"+lane
    k=d["arm"],int(d["pair"])
    assert k not in rows[lane],(lane,k)
    rows[lane][k]=d
assert sum(proof)==sign,(proof,sign)
assert set(rows)==set(lanes),(set(rows),lanes)
result={}
for lane,group in rows.items():
    assert set(group)=={(a,i) for a in arms for i in range(n_pairs)},(lane,list(group))
    evidence={}
    for key in ("files","picked","written","live","orphan","outside","final"):
        if key in group[control,0]:
            values={int(d[key])for d in group.values()}
            assert len(values)==1,(lane,key,values)
            evidence[key]=values.pop()
    if a.study=="2930":
        assert (evidence["picked"],evidence["written"])==((0,0)if lane=="all-live" else(13,2))
    if a.study=="2933":
        assert evidence["picked"]>=8 and evidence["written"]>0
    if a.study=="2934":
        assert all(evidence[k]>0 for k in ("picked","written","outside","final"))
    out={}
    for variant in arms[1:]:
        out[variant]={}
        for c in ("cpu","wall","alloc","mallocs", *(("dirsync",) if a.study=="2945" else ())):
            stock,trial=([int(group[(x,i)][c])for i in range(n_pairs)]for x in (control,variant))
            assert min(stock)>0 and min(trial)>0
            out[variant][c]={"paired_median":median(y/x for x,y in zip(stock,trial)),
                             "below_stock":sum(y<x for x,y in zip(stock,trial)),
                             "median_stock":median(stock),"median_trial":median(trial)}
    if a.study=="2945":
        assert set(physical[lane])==set(arms)
        for k in ("initial","final","group_syncs"):
            assert len({row[k] for row in physical[lane].values()})==1,(lane,k)
        assert physical[lane][control]["peak_extra"] > 0
        evidence["file_block_samples"]=physical[lane]
    result[lane]={"exact":evidence,"comparisons":out}
print(json.dumps({"study":a.study,"signed":sign,"lanes":result},indent=2))
