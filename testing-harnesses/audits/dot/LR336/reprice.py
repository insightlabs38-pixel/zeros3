"""Descriptive re-analysis only. Does not reclassify the frozen DF56 tests."""
from collections import defaultdict
from pathlib import Path
import csv
import gzip
import json
import re
import statistics as S
import sys

def read(p):
    rows=defaultdict(dict)
    with gzip.open(p,"rt") as f:
        for ln in f:
            r=json.loads(ln)
            cohort,rep,arm=re.fullmatch(r"([a-z0-9]+)-r(\d+)-(df55|split|txn)",r["label"]).groups()
            mutations=[x for x in r["phases"] if x["ops"] and (x["phase"].startswith("put") or x["phase"]=="delete")]
            ops=sum(x["ops"] for x in mutations)
            errors=sum(x["errors"] for x in mutations)
            logical=sum(x["logical_bytes"] for x in mutations)
            # Include drain and stop: no moving work out of the measured window.
            write=sum(x["disk"]["SectorsW"]*512 for x in r["phases"])
            ios=sum(x["disk"]["Writes"] for x in r["phases"])
            final=next(x["alloc"] for x in r["phases"] if x["phase"]=="final")
            # A physical footprint of the actual format (regular persisted files,
            # not directory/B-tree bytes) is a useful descriptive denominator,
            # not a hard byte floor after accounting for rewrite/sharing/holes.
            persisted=sum(size for name,(_,size,_) in final["by_class"].items() if name!="dirs")
            rows[(cohort,int(rep))][arm]=(ops,errors,logical,write,ios,persisted)
    return rows

w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("lane","cohort","rep","errors_each","submitted","logical_bytes_per_op","df55_disk_B/op","txn_disk_B/op","total_ratio","df55_persisted_B/op","txn_persisted_B/op","df55_minus_P_B/op","txn_minus_P_B/op","residual_saving","df55_writes/op","txn_writes/op","split_disk_B/op"))
for p in sys.argv[1:]:
 for (cohort,rep),r in sorted(read(p).items()):
    assert set(r)=={"df55","split","txn"}
    a,s,b=(r[k] for k in ("df55","split","txn"))
    assert a[:3]==s[:3]==b[:3]
    n,err,L,A,I,P=a
    _,_,_,B,J,Q=b
    residual=(A-P)-(B-Q)
    assert min(A-P,B-Q)>0
    w.writerow((Path(p).parent.name,cohort,rep,err,n,*(round(k,3) for k in (L/n,A/n,B/n,B/A,P/n,Q/n,(A-P)/n,(B-Q)/n,residual/(A-P),I/n,J/n,s[3]/n))))
