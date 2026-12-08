from pathlib import Path
from hashlib import sha256
import json
import sys
root=Path(sys.argv[1])
for f in ("typebox","vuecore"):
 for i in (1,2):
  compare=None
  for k in ("cold","warm","upgrade","newwarm","nocache"):
   p=root/f"{f}.{i}.{k}.json"
   d=json.loads(p.read_text())
   h=sha256(json.dumps([d["planned"],d.get("changes",[])],sort_keys=True,separators=(",",":")).encode()).hexdigest()
   if compare is None:compare=h
   if h!=compare:raise ValueError(f"different native plan in {p}")
   v=d.get("reuse",{})
   t=(root/f"{f}.{i}.{k}.time").read_text().strip()
   print(f"{f} repeat={i} phase={k} elapsed_user_sys_RSS_KiB={t!r} hits={v.get('option_hits',0)} misses={v.get('option_misses',0)} written={v.get('written',0)} encoded={v.get('written_bytes',0)} plan={h} exact=true")
