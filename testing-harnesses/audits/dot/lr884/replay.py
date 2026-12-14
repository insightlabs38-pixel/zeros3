#!/usr/bin/env python3
"""Model exact counters and avoided metadata visits, not Go time or IO."""
from pathlib import Path
from hashlib import sha256
import collections, json, sys, tarfile

root=Path(sys.argv[1] if len(sys.argv)>1 else ".")
families=collections.defaultdict(list)
for line in (root/"lr874/archive-inputs.sha256").read_text().splitlines():
    digest,rel=line.split()
    p=root/rel
    assert sha256(p.read_bytes()).hexdigest()==digest
    rows={}
    with tarfile.open(p) as a:
        for m in a:
            if m.isfile() and "/" in m.name:
                content=a.extractfile(m).read()
                rows[m.name.split("/",1)[1]]=(sha256(content).digest(),m.size)
    family="curl" if p.name.startswith("curl") else "libarchive"
    families[family].append((p.name,rows))

for fam, releases in families.items():
    previous={}
    retained=[]
    for label,new in sorted(releases):
        for key,(digest,size) in previous.items():
            if key not in new or new[key][0]!=digest:
                retained.append((fam,key,size))
        previous=new
    current=[(fam,k,v[1]) for k,v in previous.items()]
    names=sorted(previous)
    # Measured names and logical sizes; the session schedule is synthetic.
    # Alternate empty and nonempty upload IDs and spread across prefixes.
    ups=[(fam,k,tuple(min(65536,max(0,previous[k][1]-i))
                      for i in range(0,min(previous[k][1],16*65536),65536))
          if i%2==1 else ()) for i,k in enumerate(names[::3])]
    # Another bucket provides correctly excluded entries; an empty one
    # must still be visible in total/scoped bucket counts.
    buckets={fam,"other","empty"}
    current.extend(("other",k,n) for _,k,n in current[:20])
    retained.extend(("other",k,n) for _,k,n in retained[:20])
    ups.extend(("other",k,parts) for _,k,parts in ups[:20])
    of=collections.Counter(k.split("/")[0]+"/" for k in names if "/" in k)
    prefix=of.most_common(1)[0][0]
    for scope in [("","",""),(fam,"",""),(fam,prefix,""),(fam,"",names[len(names)//2]),("empty","",""),("absent","","")]:
        b,p,key=scope
        def match(bucket,name):
            return (not b or b==bucket) and name.startswith(p) and (not key or key==name)
        def tally(rows):
            selected=[n for bucket,k,n in rows if match(bucket,k)]
            return len(selected),sum(selected)
        old=list(tally(current)+tally(retained)+tally((u,k,sum(parts)) for u,k,parts in ups))
        old.append(len(buckets) if not b else int(b in buckets))
        counters=[0]*7
        for j,rows in [(0,current),(2,retained)]:
            for u,k,n in rows:
                if match(u,k):
                    counters[j]+=1;counters[j+1]+=n
        for u,k,part in ups:
            if match(u,k):
                counters[4]+=1
                for n in part:counters[5]+=n
        counters[6]=len(buckets) if not b else int(b in buckets)
        assert counters==old
        counts=dict(current=len(current),history=len(retained),uploads=len(ups),
                    parts=sum(len(part) for _,_,part in ups))
        print(json.dumps(dict(family=fam,scope=scope,observed=counts,exact=old,
                  avoided_duplicate_current=len(current),
                  further_history_rows=len(retained),
                  further_upload_rows=len(ups),
                  further_part_slots=sum(len(part) for _,_,part in ups),
                  matching_part_slots=sum(len(part) for u,k,part in ups if match(u,k))),sort_keys=True))
