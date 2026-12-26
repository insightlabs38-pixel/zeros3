import json,hashlib
import produce as p
from deltalake import DeltaTable,write_deltalake
root=p.root;dst=root/"dv";old=json.loads((root/"producer-receipts.json").read_text())
try:
 p.capture(dst)
 write_deltalake(str(dst),p.b,mode="append");p.capture(dst).create_checkpoint()
 write_deltalake(str(dst),p.c,mode="append");p.capture(dst)
 t=DeltaTable(str(dst));t.delete("row_id >= 20000 and row_id < 20513");p.capture(dst).create_checkpoint()
 write_deltalake(str(dst),p.n,mode="overwrite",predicate="part = 'alpha space'");p.capture(dst).create_checkpoint()
 old["cases"]["dv"]={"complete":True}
except Exception as e:
 old["cases"]["dv"]={"complete":False,"error":type(e).__name__+": "+str(e)}
 print(old["cases"]["dv"])
old["snapshots"]=[x for x in old["snapshots"] if x["table"]!="dv"]+p.receipts
old["files"]=[]
for f in sorted(root.rglob("*")):
 if f.is_file() and f.name!="producer-receipts.json":
  b=f.read_bytes();old["files"].append({"path":str(f.relative_to(root)),"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest()})
(root/"producer-receipts.json").write_text(json.dumps(old,indent=2)+"\n")
print(old["cases"],[(r["table"],r["version"],r["rows"]) for r in p.receipts])
