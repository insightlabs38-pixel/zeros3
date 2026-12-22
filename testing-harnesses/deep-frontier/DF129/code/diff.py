"""diff.py A.jsonl B.jsonl: per epoch storage, writes and the form and modeled read (ms, program MB) of every version."""
import json,sys
A,B=[[json.loads(l) for l in open(p)] for p in sys.argv[1:3]]
e=lambda v:v[1]+v[2]*1.5+v[3]*3+v[4]*30+v[7]*100+v[5]*.06
for a,b in zip(A,B):
    for n,r in(("A",a),("B",b)):
        print(n,"e%d auth %.2f wr %.1f cpu %.1f slices %d fail %s |"%(r["epoch"],r["auth"]/1e6,r["wr"]/1e6,r["cpu"],r["slices"],r["failed"])," ".join("%s:%s %.0f/%.2f"%(k.split("/")[-1][:2],r["forms"].get(k,"?"),e(v),v[4]+v[7]) for k,v in sorted(r["model"].items())))
