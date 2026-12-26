import produce as p
import json
from hudi import HudiTable
root=p.root;rec=json.loads((root/"producer-receipts.json").read_text())
rows=rec["snapshots"]
def save(): (root/"producer-receipts.json").write_text(json.dumps(rec,indent=2)+"\n")
path=root/"mor-v9";t=HudiTable(str(path));expected={x["id"]:x for x in p.data(t)}
for step,rev,count in [(7,3,29),(8,4,37)]:
 tab=p.rows("actual-near-new",20000,count,"unicode-β",rev);r=t.upsert(tab)
 for x in tab.to_pylist():expected[x["id"]]=x
 rows.append(p.capture("mor-v9",path,t,step,r,expected));save()
# Replace one partition atomically (new file groups, prior data remains on disk).
for name,step in [("cow-v9",6),("mor-v9",9)]:
 path=root/name;t=HudiTable(str(path));expected={x["id"]:x for x in p.data(t)}
 tab=p.rows("stable-edit-new",40000,203,"pct%literal",5)
 r=t.dynamic_partition_overwrite(tab)
 expected={k:x for k,x in expected.items() if x["part"]!="pct%literal"}
 for x in tab.to_pylist():expected[x["id"]]=x
 rows.append(p.capture(name,path,t,step,r,expected));save()
print("extended capture count",len(rows))
