from pathlib import Path
import hashlib,json,sys
root=Path(sys.argv[1])/'src'
rows=[]
def walk(p):
 for q in sorted(p.iterdir(),key=lambda x:x.name):
  if len(rows)>=256:return
  if q.is_dir() and not q.is_symlink():walk(q)
  elif q.suffix=='.go' and q.is_file():
   b=q.read_bytes()
   if 4096<=len(b)<=16<<20:rows.append(dict(name=str(q.relative_to(root)),bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
walk(root);assert len(rows)==256
print(json.dumps(rows,sort_keys=True))
