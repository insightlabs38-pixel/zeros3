from pathlib import Path
import hashlib,json,sys
old,new=(Path(x) for x in sys.argv[1:3]);paths=sorted(set(str(p.relative_to(old)) for p in old.rglob('*.go') if p.is_file() and not p.is_symlink() and 0<p.stat().st_size<=65536) & set(str(p.relative_to(new)) for p in new.rglob('*.go') if p.is_file() and not p.is_symlink() and 0<p.stat().st_size<=65536));changed=[];same=[]
for p in paths:
 a=(old/p).read_bytes();b=(new/p).read_bytes();r=dict(path=p,old_size=len(a),new_size=len(b),old_sha=hashlib.sha256(a).hexdigest(),new_sha=hashlib.sha256(b).hexdigest());(changed if a!=b else same).append(r)
# Deterministic distributed sample across the true changed and mostly unchanged path sets.
def sample(v,n):return [v[i*(len(v)-1)//(n-1)] for i in range(n)] if n>1 else v[:n]
x=sample(changed,min(256,len(changed)));y=sample(same,1024-len(x));assert len(x)+len(y)==1024 and len({r['path'] for r in x+y})==1024 and len(x)>0
print(json.dumps(dict(changed=len(x),unchanged=len(y),actual_changed_pool=len(changed),actual_unchanged_pool=len(same),files=sorted(x+y,key=lambda r:r['path'])),sort_keys=True,separators=(',',':')))
