from pathlib import Path
import json,statistics
print("aliases\tmode\tn\tmedian_B\tmedian_cpu_ns\trecords\tcomponents\taffected_ids")
for mode in ("stock","combined"):
 grouped={}
 for l in Path(f"raw/alias-scale-{mode}.txt").read_text().splitlines():
  if not l.startswith("DF5SCALE "):continue
  data=json.loads(l.split(" ",1)[1])
  if data["lane"]!="memoized": continue
  grouped.setdefault(data["aliases"],[]).append(data)
 for a,v in sorted(grouped.items()):
  print(a,mode,len(v),statistics.median(o["allocated_bytes"] for o in v),statistics.median(o["cpu_ns"] for o in v),v[0]["records"],v[0]["components"],v[0]["affected_identities"],sep="\t")
