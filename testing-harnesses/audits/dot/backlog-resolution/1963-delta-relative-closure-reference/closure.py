import pathlib,re,json,hashlib,uuid,struct,zlib,urllib.parse,shutil
import pyarrow.parquet as pq
from pyroaring import BitMap64
Z85=b"0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ.-:+=^!/*?&<>()[]{}@%$#"
def z85decode(s):
 raw=s.encode("ascii");assert len(raw)%5==0
 b=bytearray()
 for i in range(0,len(raw),5):
  n=0
  for c in raw[i:i+5]:n=n*85+Z85.index(c)
  if n>=1<<32:raise ValueError("z85 range")
  b.extend(n.to_bytes(4,"big"))
 return bytes(b)
def z85encode(b):
 b+=b"\0"*((-len(b))%4);out=bytearray()
 for i in range(0,len(b),4):
  n=int.from_bytes(b[i:i+4],"big");v=bytearray(5)
  for j in range(4,-1,-1):n,r=divmod(n,85);v[j]=Z85[r]
  out.extend(v)
 return out.decode("ascii")
def safe_relative(p):
 u=urllib.parse.urlsplit(p)
 if u.scheme or u.netloc or u.query or u.fragment:raise ValueError("absolute/external URI requires explicit relocation")
 p=urllib.parse.unquote(u.path,errors="strict")
 x=pathlib.PurePosixPath(p)
 if not p or x.is_absolute() or any(v in ("",".","..") for v in p.split("/")) or "\0" in p:raise ValueError("noncanonical relative path")
 return str(x)
def dv_identity(a):
 v=a.get("deletionVector")
 return None if not v else (v["storageType"],v["pathOrInlineDv"],v.get("offset"))
def dv_file(v):
 k=v["storageType"]
 if k=="i":return None
 if k!="u":raise ValueError("absolute deletion vector requires relocation")
 s=v["pathOrInlineDv"];u=uuid.UUID(bytes=z85decode(s[-20:]));prefix=s[:-20]
 return safe_relative((prefix+"/" if prefix else "")+"deletion_vector_"+str(u)+".bin")
def dv_positions(root,v,records):
 n=v["sizeInBytes"];card=v["cardinality"]
 if v["storageType"]=="i":
  if v.get("offset") is not None:raise ValueError("inline offset")
  b=z85decode(v["pathOrInlineDv"])
  if len(b)<n or len(b)-n>3 or any(b[n:]):raise ValueError("inline padding")
  b=b[:n]
 else:
  path=root/dv_file(v);off=v.get("offset") or 0
  with path.open("rb") as f:
   if f.read(1)!=b"\1":raise ValueError("DV file version")
   f.seek(off);raw=f.read(n+8)
  if off<1 or len(raw)!=n+8 or struct.unpack_from(">I",raw)[0]!=n or zlib.crc32(raw[4:-4])!=struct.unpack_from(">I",raw,n+4)[0]:raise ValueError("DV file framing")
  b=raw[4:-4]
 if len(b)<12 or struct.unpack_from("<I",b)[0]!=1681511377:raise ValueError("DV magic")
 bm=BitMap64.deserialize(b[4:])
 if len(bm)!=card or bm and bm.max()>=records:raise ValueError("DV cardinality/row bound")
 return bm
def clean(v,key=None):
 if isinstance(v,dict):return {k:clean(x,k) for k,x in v.items() if x is not None}
 if isinstance(v,list):
  if key in ("partitionValues","configuration","options","tags"):return {k:x for k,x in v}
  return [clean(x) for x in v]
 return v
def actions(p):
 if p.suffix==".json":
  for line in p.open():
   if line.strip():yield json.loads(line)
 else:
  for batch in pq.ParquetFile(p).iter_batches(batch_size=1024):
   for x in batch.to_pylist():
    a=clean(x)
    if a:yield a
class State:
 def __init__(self):
  self.live={};self.meta=None;self.protocol=None;self.txn={};self.domains={};self.tomb={}
 def reconcile(self,rows,checkpoint=False):
  a={};r={}
  for row in rows:
   for k,v in row.items():
    if k=="add":
     p=safe_relative(v["path"])
     if p in a:raise ValueError("multiple adds for current path")
     a[p]=v
    elif k=="remove":
     p=safe_relative(v["path"]);key=(p,dv_identity(v))
     if key in r:raise ValueError("duplicate remove logical identity")
     r[key]=v
    elif k=="metaData":self.meta=clean(v)
    elif k=="protocol":self.protocol=clean(v)
    elif k=="txn":self.txn[v["appId"]]=v
    elif k=="domainMetadata":self.domains[v["domain"]]=v
  for (p,dv),v in r.items():
   if p in self.live and dv_identity(self.live[p])==dv:del self.live[p]
   self.tomb[p,dv]=v
  for p,v in a.items():
   k=(p,dv_identity(v))
   if k in r:raise ValueError("same logical file added and removed")
   self.live[p]=v;self.tomb.pop(k,None)
 def digest(self):
  # Same logical current descriptors, metadata/protocol and exact physical source bytes.
  return hashlib.sha256(json.dumps({"protocol":self.protocol,"metadata":self.meta,"files":{k:{"size":v["size"],"dv":dv_identity(v),"partition":v.get("partitionValues")} for k,v in sorted(self.live.items())}},sort_keys=True,default=str,separators=(",",":")).encode()).hexdigest()
def candidates(root,target):
 log=root/"_delta_log";parts={};out=[]
 for p in log.iterdir():
  m=re.fullmatch(r"(\d{20})\.checkpoint\.parquet",p.name)
  if m and int(m[1])<=target:out.append((int(m[1]),[p]))
  m=re.fullmatch(r"(\d{20})\.checkpoint\.(\d{10})\.(\d{10})\.parquet",p.name)
  if m and int(m[1])<=target:
   parts.setdefault((int(m[1]),int(m[3])),{})[int(m[2])]=p
  m=re.fullmatch(r"(\d{20})\.checkpoint\.[0-9a-fA-F-]+\.(json|parquet)",p.name)
  if m and int(m[1])<=target:out.append((int(m[1]),[p]))
 for (v,n),p in parts.items():
  if n>0 and set(p)==set(range(1,n+1)):out.append((v,[p[i] for i in range(1,n+1)]))
 return sorted(out,key=lambda x:(x[0],len(x[1])==1),reverse=True)
def checkpoint(root,v,files):
 state=State();selected=set(files);rows=[];sidecars=[]
 for p in files:
  for a in actions(p):
   if "checkpointMetadata" in a and a["checkpointMetadata"]["version"]!=v:raise ValueError("checkpoint metadata version")
   if "sidecar" in a:sidecars.append(a["sidecar"])
   else:rows.append(a)
 if sidecars and any("add" in a or "remove" in a for a in rows):raise ValueError("mixed embedded/sidecar actions")
 for x in sidecars:
  path=safe_relative(x["path"])
  if "/" not in path:path="_delta_log/_sidecars/"+path
  if not path.startswith("_delta_log/_sidecars/"):raise ValueError("outside sidecars")
  p=root/path
  if p.stat().st_size!=x["sizeInBytes"] or p in selected:raise ValueError("sidecar identity")
  selected.add(p)
  for a in actions(p):
   if any(k not in ("add","remove") for k in a):raise ValueError("sidecar contains non-file action")
   rows.append(a)
 state.reconcile(rows,True)
 if not state.meta or not state.protocol:raise ValueError("incomplete checkpoint")
 return state,selected
def plan(root,target,force_genesis=False):
 root=pathlib.Path(root);log=root/"_delta_log";chosen=-1;selected=set();state=None
 if not force_genesis:
  for v,files in candidates(root,target):
   try:state,selected=checkpoint(root,v,files);chosen=v;break
   except (ValueError,FileNotFoundError,OSError):continue
 if state is None:state=State()
 for v in range(chosen+1,target+1):
  p=log/f"{v:020}.json"
  if not p.is_file():raise ValueError(f"unavailable commit {v} after checkpoint {chosen}")
  state.reconcile(actions(p));selected.add(p)
 if not state.protocol or not state.meta:raise ValueError("no protocol/metadata")
 files=set(selected)
 for p,a in state.live.items():
  path=root/p
  if path.stat().st_size!=a["size"]:raise ValueError("active size mismatch")
  files.add(path)
  if v:=a.get("deletionVector"):
   records=json.loads(a["stats"])["numRecords"]
   dv_positions(root,v,records)
   if dp:=dv_file(v):files.add(root/dp)
 if (p:=log/f"{target:020}.crc").exists():files.add(p)
 # Deliberately omit last_checkpoint pointer when it may name a newer version;
 # listing the exact copied checkpoint/log chain is sufficient.
 return state,{str(p.relative_to(root)) for p in files},chosen
def copy(root,dest,paths):
 for p in sorted(paths):
  src=root/p;out=dest/p;out.parent.mkdir(parents=True,exist_ok=True)
  shutil.copyfile(src,out)
  if hashlib.sha256(src.read_bytes()).digest()!=hashlib.sha256(out.read_bytes()).digest():raise ValueError("copy identity")
