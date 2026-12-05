#!/usr/bin/env python3
"""Price each observed complete admission policy, optionally declining it."""
import re
import sys

print("width\tcohort\tbaseline\tlocal_refine_priced\tglobal_priced\tgroup_priced\tbest_bytes\tdelta\tsaved_pct")
for row in open(sys.argv[1]):
    if "l46-combined " not in row:
        continue
    d = dict(re.findall(r'(\w+)=(\[[^]]+\]|[^ \n]+)', row))
    for k in ['width','base','local_refine','refine_bank','global','group','glob_bank','group_bank']:
        d[k] = int(d[k])
    def price(k, bank):
        _, pooled, refined, both = map(int,d[k+"_modes"].strip("[]").split())
        return d[k] + bank*bool(pooled or both) + d["refine_bank"]*bool(refined or both)
    b=d["base"]
    l=d["local_refine"]+d["refine_bank"]
    g,h=price("global",d["glob_bank"]),price("group",d["group_bank"])
    best=min(b,l,g,h)
    print(d["width"],d["cohort"],b,l,g,h,best,best-b,f"{100*(b-best)/b:.3f}",sep="\t")
