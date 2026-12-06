"""Compare live index snapshots and exact native digest receipts."""
import argparse,csv
from pathlib import Path
import sys
p=argparse.ArgumentParser()
p.add_argument("logs",type=Path,nargs="+")
a=p.parse_args()
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("variant","case","forced_gc","phases","peak_index_arrays_B","peak_indexes","peak_phase","builds","peak_heap_delta_B","allocated_B","meta_sha256","component_order_sha256"))
base=None
for f in a.logs:
    text=f.read_text()
    assert text.rstrip().endswith("\nPASS"),f
    checks={}
    for l in text.splitlines():
        if ': physical69' not in l:continue
        x=l.split(': physical69',1)[1].replace(chr(92)+'t',chr(9)).strip().split(chr(9))
        assert len(x)==11,x
        name,gc,st,*rest=x
        pt,intn,phase,build,heap,alloc=map(int,rest[:6])
        sig=(st,*rest[-2:])
        assert name not in checks
        checks[name]=sig
        w.writerow((f.stem,name,gc,st,pt,intn,phase,build,heap,alloc,*rest[-2:]))
    if base is None:base=checks
    else:assert base==checks,(f,base.keys()^checks.keys())
