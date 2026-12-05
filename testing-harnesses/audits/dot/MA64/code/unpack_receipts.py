"""Restore individual text receipts from labelled bundles into a scratch subdirectory."""
import re,sys
from pathlib import Path
out=Path(sys.argv[1])/"raw"
out.mkdir(parents=True,exist_ok=True)
seen={}
for src in sys.argv[2:]:
 path=Path(src)
 key=None
 parts=[]
 def flush():
  if key is None:return
  b="".join(parts).strip("\n")+"\n"
  if key in seen and seen[key]!=b:raise ValueError((key,"distinct duplicate receipt"))
  seen[key]=b
 for l in path.read_text().splitlines(keepends=True):
  m=re.fullmatch(r"--- raw/([A-Za-z0-9_.-]+\.txt) ---\n?",l)
  if m:
   flush()
   key=m[1]
   parts=[]
  elif key is not None:parts.append(l)
 flush()
for k,b in seen.items():
 p=out/k
 if p.exists() and p.read_text().strip("\n")!=b.strip("\n"):raise ValueError((k,"refusing to replace existing receipt"))
 if not p.exists():p.write_text(b)
print(len(seen),"receipts restored")
