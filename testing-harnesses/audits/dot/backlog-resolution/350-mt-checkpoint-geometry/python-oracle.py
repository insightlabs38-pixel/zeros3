import hashlib,json,random,struct,sys
from pathlib import Path
out=Path(sys.argv[1]);out.mkdir(exist_ok=True)
r=random.Random(5489);_,state,_=r.getstate()
size=16<<20
spec={"segments":[{"bytes":size,"random":{"generator":"mt19937","state":[str(x) for x in state[:-1]],"pos":state[-1]}}]}
(out/"source.json").write_text(json.dumps(spec,separators=(",",":")))
h=hashlib.sha256()
with (out/"data.bin").open("wb") as f:
 for _ in range(size//65536):
  b=struct.pack("<16384I",*(r.getrandbits(32) for _ in range(16384)))
  f.write(b);h.update(b)
print("python stdlib known seed",5489,"bytes",size,"state_pos",state[-1],"sha256",h.hexdigest())
