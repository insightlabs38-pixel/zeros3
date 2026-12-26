from pathlib import Path
import hashlib,collections,json
base=Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216')
files=[base/'lr904/tmp/ext4.raw',base/'lr912/inputs/sqlite-sparse.raw',base/'lr912/inputs/sqlite-dense.raw',Path('/tmp/zs-base211/zeros3.go'),base/'ma3434/fixture/curl-8.24.0.tar.gz',base/'lr964/data/qwen-mlp.raw']
out=[]
for p in files:
 h=hashlib.sha256();seen=collections.Counter();zeros=0;n=0;total=0;by=collections.Counter()
 with p.open('rb') as f:
  while b:=f.read(65536):
   h.update(b);total+=len(b);n+=1
   k=(len(b),hashlib.sha256(b).hexdigest())
   if not any(b):zeros+=1
   else:by[k]+=1
   seen[k]+=1
 out.append(dict(path=str(p),sha256=h.hexdigest(),size=total,pages=n,distinct=len(seen),zero_pages=zeros,nonzero_duplicate_pages=sum(x-1 for x in by.values()),nonzero_distinct=len(by),largest_multiplicity=max(seen.values()),raw_repeat_pages=n-len(seen)))
print(json.dumps(out,indent=2))
