#!/usr/bin/env python3
"""DF87 planning work counts, not a remote endpoint or GET benchmark."""
import csv, itertools, sys
P=16384
def pages(row):
    body,object_id,lo,hi=row
    return [(body,object_id,k) for k in range(lo//P,(hi-1)//P+1)]
def plan(rows,cap,group):
    seen=set()
    run={}
    i=0
    for row in rows:
        if len(seen)>=cap:break
        i+=1
        for body,oid,p in pages(row):
            k=body if group=='stub' else oid
            seen.add((k,p))
            run.setdefault(k,set()).add(p)
    distinct=len({(o,p) for row in rows[:i] for _,o,p in pages(row)})
    submissions=sum(sum(a-b>1 for a,b in itertools.pairwise(sorted(ps)))+(1 if ps else 0) for ps in run.values())
    return i,len(seen),distinct,submissions

w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('lane','page_cap','group','records_planned','charged_pages','distinct_object_pages','submitted_runs'))
# Small bundle members can be shorter than a cached page and have non-aligned starts.
cases={
 'adjacent_bundle':[(f's{i}', 'root/key/SHA',i*6000+97,i*6000+5900) for i in range(128)],
 'same_bundle_with_gaps':[(f's{i}', 'root/key/SHA',i*50000+97,i*50000+5900) for i in range(128)],
 'distinct_bundle_objects':[(f's{i}', f'root/key{i}/SHA',97,5900) for i in range(128)],
 'same_stub_controls': [('stub', 'root/key/SHA',i*6000+97,i*6000+5900) for i in range(128)],
}
for k,v in cases.items():
    for cap in [16,64,256]:
        a,b=plan(v,cap,'stub'),plan(v,cap,'object')
        assert b[0]>=a[0] and b[1]==b[2]
        for group,r in [('stub',a),('object',b)]:w.writerow((k,cap,group,*r))
