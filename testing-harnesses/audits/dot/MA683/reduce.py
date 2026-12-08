from pathlib import Path
from hashlib import sha256
from collections import Counter
import json,re,sys
root=Path(sys.argv[1])
print("family\tphase\thits\tcache_stamps\tunique_stamp_paths\tcache_opens\tcache_reads\tplan")
for cohort in ("typebox","vuecore"):
 expected=None
 for arm in ("stock","pool"):
  path=root/f"{cohort}.{arm}.warm.json"
  p=json.loads(path.read_text())
  assert p["reuse"].get("option_misses",0)==0
  assert p["reuse"].get("written",0)==0
  h=sha256(json.dumps([p["planned"],p.get("changes",[])],sort_keys=True,separators=(",",":")).encode()).hexdigest()
  if expected is None:expected=h
  else:assert expected==h
  cnt=Counter();stamp=set()
  for l in (root/f"{cohort}.{arm}.trace").read_text().splitlines():
   m=re.match(r"^\d+\s+(openat|close|read|pread64|utimensat|newfstatat)\(",l)
   if not m or "/plan-cache/" not in l:continue
   cnt[m[1]]+=1
   if m[1]=="utimensat":
    what=re.search(r'/plan-cache/([A-Z][a-f0-9]{64})',l)
    if what:stamp.add(what[1])
  print(cohort,arm,p["reuse"].get("option_hits",0),cnt["utimensat"],len(stamp),cnt["openat"],cnt["read"]+cnt["pread64"],h,sep="\t")
