from pathlib import Path
from hashlib import sha256
import json,sys
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"lr1094"))
from footer import parse

root=Path(sys.argv[1])
cases=['base','update-single','update-scattered','append-tail']
def vlen(n):return max(1,(n.bit_length()+6)//7)
def plan(name,width):
 p=root/f"{name}.vortex"; b=p.read_bytes();s=parse(p)
 frags=[];old=0
 def add(a,z): 
    if a<z:frags.append((a,z))
 for a,z in sorted(s["segments"]):
    add(old,a)
    if width: frags.extend((i,min(i+width,z)) for i in range(a,z,width))
    else: add(a,z)
    old=z
 add(old,len(b))
 assert frags[0][0]==0 and frags[-1][-1]==len(b) and all(x[1]==y[0] for x,y in zip(frags,frags[1:]))
 h={sha256(b[a:z]).digest():z-a for a,z in frags}
 wire=16+vlen(len(b))+vlen(len(frags))+sum(33+vlen(z-a) for a,z in frags)
 return len(b),len(s["segments"]),h,wire
for width in (0,1024,2048,4096,8192):
 a,b,c,d=plan('base',width)
 for name in cases[1:]:
    total,segments,h,wire=plan(name,width)
    both={**c,**h}
    unique=sum(both.values())
    retained=unique+44*len(both)+d+wire
    current=sum(h.values())+44*len(h)+wire
    added=sum(n for k,n in h.items() if k not in c)
    print(json.dumps(dict(width=width,variant=name,total=total,segments=segments,new_component_bytes=added,
       retained_raw_pack_wire=retained,current_raw_pack_wire=current)),flush=True)
