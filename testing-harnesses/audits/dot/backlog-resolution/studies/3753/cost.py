"""Actual container payload overlap and lower-bound content-addressed representation cost."""
import pathlib,sys,json,hashlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3751'))
from reference import pfor_decode,decode
base=pathlib.Path(sys.argv[1]);results=[]
def parse(b):
 n=int.from_bytes(b[4:6],'little');d,k=pfor_decode(b[6:],n);i=6+k;p=[]
 for x in d:
  z=32 if x&32 else x;p.append(bytes([x])+b[i:i+z] if z else b'');i+=z
 assert i==len(b);return p
for name in ['actual-lines']+[f'actual-shard{i}'for i in range(8)]:
 old=(base/(name+'-deleted')/'official.bin').read_bytes();new=(base/(name+'-union')/'official.bin').read_bytes()
 a,b=parse(old),parse(new);a+=[b'']*(len(b)-len(a));assert len(a)==len(b)
 same=sum(x==y and bool(x) for x,y in zip(a,b));changed=sum(x!=y for x,y in zip(a,b))
 bodies={x for x in a if x};new_bodies={x for x in b if x}-bodies
 # Assume one digest ref (32B) for each nonempty container and 1B descriptor.
 # Lower bound excludes physical header/index/checksum, so no claim of native savings.
 a_desc=len(a);b_desc=len(b)
 packed_new=sum(len(x) for x in new_bodies);refs=sum(bool(x) for x in b)*32
 results.append(dict(name=name,old_wire=len(old),new_wire=len(new),same_nonempty=same,changed_containers=changed,new_unique_container_records=len(new_bodies),new_payload_and_type=packed_new,new_head_refs_bytes=refs,new_head_minimum=packed_new+refs+b_desc,old_nonempty=sum(bool(x)for x in a),new_nonempty=sum(bool(x)for x in b)))
print(json.dumps(results,sort_keys=True,indent=2))
