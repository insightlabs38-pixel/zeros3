import collections as c
import json
import sys
from pathlib import Path

sys.path.insert(0,str(Path(__file__).parent.parent/"lr818"))
from ordinal_extent import merge,packs,windows

store,trace=sys.argv[1:]
loc,native,sizes=packs(store)
rows=json.loads(Path(trace).read_text())
assert len(rows)==432
result={}
for lane in ("range","whole"):
    stats=c.Counter(); sizes_by_n=c.Counter()
    for q in rows:
        if q["Lane"]!=lane:continue
        seq=[]
        stats["signed"]+=1
        stats["other_instrumented_runs"]+=q["Runs"]
        for r in q["Recs"] or []:
            k=bytes.fromhex(r["Key"].removeprefix("&"))
            candidates=[p for p in loc[k] if p[2]-r["Stored"]==r["Offset"]
                          and p[3]==r["Logical"] and p[4]==r["Codec"]]
            assert len(candidates)==1,(k.hex(),r)
            seq.append(candidates[0])
        sizes_by_n[len(seq)]+=1
        stats["observed_records"]+=len(seq)
        stats["distinct_record_bytes"]+=sum(b-a for _,a,b,_,_ in set(seq))
        for order in ("observed","physical"):
            data=seq if order=="observed" else sorted(seq)
            for gap in (0,4096,65536):
                n,b=merge(data,gap,1<<20)
                stats[f"{order}/{gap}/runs"]+=n
                stats[f"{order}/{gap}/bytes"]+=b
        for w in (16384,65536,131072):
            n,b=windows(seq,w,sizes)
            stats[f"aligned/{w}/runs"]+=n
            stats[f"aligned/{w}/bytes"]+=b
    assert stats["signed"]==216
    result[lane]=dict(records_per_request=dict(sizes_by_n),**stats)
print(json.dumps(dict(native_pack_records=native,lanes=result),sort_keys=True,indent=2))
