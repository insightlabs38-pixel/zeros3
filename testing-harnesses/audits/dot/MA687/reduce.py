import hashlib,json,sys
from pathlib import Path
root=Path(sys.argv[1])
for family in ("typebox","vuecore"):
 ref=None
 for mode in ("stock","hold"):
  for i in (1,2,3):
   row=json.loads((root/f"{family}.{mode}.{i}.json").read_text())
   assert row["reuse"].get("option_misses",0)==0 and row["reuse"].get("written",0)==0
   h=hashlib.sha256(json.dumps([row["planned"],row.get("changes",[])],sort_keys=True,separators=(",",":")).encode()).hexdigest()
   if ref is None:ref=h
   assert ref==h
   print(family,mode,i,"heap_mib",row["heap_mib"],"whole_s",row["seconds"],"option_hits",row["reuse"]["option_hits"],"digest",h,"exact=true")
