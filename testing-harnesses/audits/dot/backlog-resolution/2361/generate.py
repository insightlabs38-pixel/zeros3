import argparse,hashlib,io,json,tarfile,sys
from pathlib import Path
import numpy as np
sys.path.insert(0,str(Path(__file__).resolve().parent.parent/"2360"))
from reference import PIN,coo,canonical,pack,sha
ap=argparse.ArgumentParser();ap.add_argument("archive",type=Path);ap.add_argument("result",type=Path);ap.add_argument("out",type=Path);args=ap.parse_args()
raw=args.archive.read_bytes();assert sha(raw)==PIN;expected=json.loads(args.result.read_text())
args.out.mkdir(exist_ok=True,parents=True)
with tarfile.open(fileobj=io.BytesIO(raw),mode="r:gz") as t:
 u,_,_=coo(t,"extr1b_S");u=np.sort(u);coords=u.astype("<u8").tobytes();(args.out/"coords.bin").write_bytes(coords)
 m={"CoordinatesSHA":sha(coords),"Slots":len(u),"Rows":2836,"Cols":2836,"Versions":[]}
 for i in range(1,45):
  k,v,ah=coo(t,f"extr1b_A_{i:02d}");z,_,zh=coo(t,f"extr1b_Zeros_{i:02d}");s=np.zeros(len(u),dtype="u1");val=np.zeros(len(u),dtype="<u8");ix=np.searchsorted(u,k);zi=np.searchsorted(u,z);s[ix]=2;val[ix]=v;s[zi]=1
  rows=canonical(u[s!=0],s[s!=0],val[s!=0]);h=sha(rows.tobytes());assert h==expected["source"]["versions"][i-1]["semantic_sha256"]
  version={"Version":i,"SemanticSHA":h,"Numeric":len(k),"Zeros":len(z),"Layouts":{}}
  for name in ("independent","stable"):
   ps=[rows[j:j+1024].tobytes() for j in range(0,len(rows),1024)] if name=="independent" else [pack(s[j:j+1024],val[j:j+1024]) for j in range(0,len(u),1024)]
   p=args.out/name/str(i);p.mkdir(parents=True,exist_ok=True)
   for j,b in enumerate(ps):(p/f"{j:04d}.bin").write_bytes(b)
   version["Layouts"][name]=[{"SHA":sha(b),"Bytes":len(b)} for b in ps]
  # One actual explicit zero and one actual numeric row per version, independent semantic proof.
  zidx=int(zi[0]);nidx=int(ix[len(ix)//2]);rr=int(u[nidx]//2836)
  qs=[(int(u[zidx]//2836),int(u[zidx]//2836)+1,int(u[zidx]%2836),int(u[zidx]%2836)+1),(rr,rr+1,0,2836)]
  version["Queries"]=[]
  for r0,r1,c0,c1 in qs:
   sel=rows[(rows["k"]//2836>=r0)&(rows["k"]//2836<r1)&(rows["k"]%2836>=c0)&(rows["k"]%2836<c1)]
   version["Queries"].append({"R0":r0,"R1":r1,"C0":c0,"C1":c1,"Rows":len(sel),"SHA":sha(sel.tobytes())})
  m["Versions"].append(version)
 p=args.out/"manifest.json";p.write_text(json.dumps(m,separators=(",",":"))+"\n");print(sha(p.read_bytes()))
