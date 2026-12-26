import pathlib,re,json,hashlib,struct,io,tempfile,shutil,collections
from fastavro import reader
import pyarrow.parquet as pq
from hudi import HudiTable,HudiReadOptions
from produce import digest,data,val
root=pathlib.Path(__file__).parent/"data"
def rel(s):
 if not s or s.startswith("/") or "\0" in s or "://" in s or any(x in ("",".","..") for x in s.split("/")):raise ValueError("nonrelative Hudi path")
 return s
def joined(part,name):return rel((part+"/" if part else "")+name)
def timeline(table,cut=None):
 meta=table/".hoodie";p=meta/"timeline";events=[]
 history=p/"history"
 if history.exists() and any(x.is_file() and x.stat().st_size for x in history.rglob("*")):raise ValueError("archived timeline requires separate LSM reader")
 for f in p.iterdir():
  if not f.is_file():continue
  m=re.fullmatch(r"(\d+)_(\d+)\.([a-z]+)",f.name)
  if not m:continue
  requested,completion,kind=m.groups()
  if cut is not None and completion>cut:continue
  if kind not in ("commit","deltacommit","replacecommit"):
   if kind in ("clean","savepoint","indexing"):continue
   raise ValueError("unhandled completed action "+kind)
  with f.open("rb") as h:rows=list(reader(h))
  assert len(rows)==1
  events.append((requested,completion,kind,rows[0]))
 events.sort(key=lambda x:x[1])
 # This reference qualifies the sequential writer timeline only.
 assert all(a[0]<b[0] and a[1]<=b[1] for a,b in zip(events,events[1:]))
 return events
def slices(table,cut=None):
 by={};events=timeline(table,cut);sizes={};instants={e[0] for e in events}
 for req,completion,kind,m in events:
  for part,ids in (m.get("partitionToReplaceFileIds") or {}).items():
   for ident in ids:
    if (part,ident) not in by:raise ValueError("unknown replaced file group")
    del by[part,ident]
  for part,writes in (m.get("partitionToWriteStats") or {}).items():
   for w in writes:
    ident=w["fileId"];path=rel(w["path"]);part2=w.get("partitionPath")
    if part2 is not None and part2!=part:raise ValueError("partition mismatch")
    if str(pathlib.PurePosixPath(path).parent)!=part and not (not part and "/" not in path):raise ValueError("physical partition mismatch")
    name=pathlib.PurePosixPath(path).name;key=(part,ident);current=by.get(key)
    if name.startswith(".") and ".log." in name:
     if not name.startswith("."+ident+"_"):raise ValueError("log group identity")
     base_name=w.get("baseFile")
     if base_name and base_name!="null":
      base=joined(part,base_name)
      if current is None:current={"base":base,"logs":[]}
      if current["base"]!=base:raise ValueError("log refers to different base")
     elif current is None:current={"base":None,"logs":[]}
     for q in [path,*[joined(part,x) for x in (w.get("logFiles") or [])]]:
      if q not in current["logs"]:current["logs"].append(q)
     by[key]=current
    else:
     if not name.startswith(ident+"_"):raise ValueError("base group identity")
     by[key]={"base":path,"logs":[]}
    if w.get("fileSizeInBytes") is not None:sizes[path]=w["fileSizeInBytes"]
 active={x for v in by.values() for x in ([v["base"]] if v["base"] else [])+v["logs"]}
 for p in active:
  f=table/p
  if not f.is_file():raise ValueError("historical required file unavailable "+p)
  if p in sizes and f.stat().st_size<sizes[p]:raise ValueError("file is smaller than committed size")
 return by,active,instants
def map_meta(b,at,limit):
 def u32():
  nonlocal at
  if at+4>limit:raise ValueError("log header length")
  x=struct.unpack_from(">I",b,at)[0];at+=4;return x
 n=u32()
 if n>(limit-at)//8:raise ValueError("log map cardinality")
 m={}
 for _ in range(n):
  k=u32();l=u32()
  if l>limit-at or k in m:raise ValueError("log metadata extent")
  m[k]=b[at:at+l].decode("utf-8");at+=l
 return m,at
def blocks(path,instants):
 b=path.read_bytes();at=0;rows=[]
 while at<len(b):
  start=at
  if b[at:at+6]!=b"#HUDI#" or at+22>len(b):raise ValueError("log magic")
  length,version,typ=struct.unpack_from(">QII",b,at+6);end=at+14+length;at+=22
  if version!=1 or end>len(b) or end-at<16:raise ValueError("log version/size")
  h,at=map_meta(b,at,end-8)
  if at+8>end-8:raise ValueError("content size")
  n=struct.unpack_from(">Q",b,at)[0];at+=8
  if n>end-8-at:raise ValueError("content bounds")
  content=b[at:at+n];at+=n
  footer,at=map_meta(b,at,end-8)
  if at!=end-8 or struct.unpack_from(">Q",b,at)[0]!=length+6:raise ValueError("reverse block length")
  at=end
  instant=h.get(0)
  if instant not in instants:raise ValueError("log block not a completed instant")
  count=None
  if typ==5:
   f=pq.ParquetFile(io.BytesIO(content));count=f.metadata.num_rows
  if typ not in (1,3,4,5,6):raise ValueError("unhandled command/log block")
  rows.append({"type":typ,"instant":instant,"content_bytes":n,"records":count,"base_positions_instant":h.get(8),"start":start,"end":end})
 return rows
rc=json.loads((root/"producer-receipts.json").read_text())["snapshots"];results=[];logs={}
for row in rc:
 name,step=row["table"],row["step"];capture=root/"captures"/name/str(step);source=root/name
 by,active,instants=slices(capture)
 final_by,final_active,_=slices(source,row["completion"])
 oracle={(x["partition"],x["file_id"]):{"base":x["base"],"logs":x["logs"]} for x in row["slices"]}
 assert by==oracle and final_by==oracle,(name,step,by,oracle)
 original={x["path"]:x for x in row["selected"]}
 for p in active:
  a=(capture/p).read_bytes();b=(source/p).read_bytes()
  assert a==b and hashlib.sha256(a).hexdigest()==original[p]["sha256"]
  if ".log." in p:
   x=blocks(capture/p,instants);logs[(name,p)]=x
 # Preserve current control metadata and selected metadata table file slices.
 md=capture/".hoodie/metadata"
 _,mdactive,mdinstants=slices(md)
 prefix=".hoodie/metadata/"
 mdcontrol={str(f.relative_to(capture)) for f in md.rglob("*") if f.is_file() and (str(f.relative_to(md)).startswith(".hoodie/") or pathlib.PurePosixPath(f.name).name.startswith(".hoodie_partition_metadata"))}
 maincontrol={p for p in original if (p.startswith(".hoodie/") and not p.startswith(prefix)) or pathlib.PurePosixPath(p).name.startswith(".hoodie_partition_metadata") and not p.startswith(prefix)}
 exact=active|maincontrol|mdcontrol|{prefix+p for p in mdactive}
 assert exact.issubset(original),(name,step,exact-original.keys())
 with tempfile.TemporaryDirectory(prefix="zs-hudi-closure-") as tmp:
  target=pathlib.Path(tmp)
  for p in exact:
   q=target/p;q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(capture/p,q)
  t=HudiTable(str(target));actual=data(t)
  assert len(actual)==row["rows"] and digest(actual)==row["digest"],(name,step,len(actual),row["rows"])
  current={x for sl in t.get_file_slices() for x in ([val(sl,"base_file_relative_path")] if val(sl,"base_file_relative_path") else [])+val(sl,"log_files_relative_paths")}
  assert current==active
 n=sum(original[p]["bytes"] for p in exact)
 results.append({"table":name,"step":step,"rows":row["rows"],"data_files":len(active),"metadata_active":len(mdactive),"full_capture_bytes":row["selected_bytes"],"recursive_closure_bytes":n,"paths":sorted(exact),"closure_files":len(exact),"digest":row["digest"]})
 print(name,step,row["rows"],len(active),len(mdactive),row["selected_bytes"],n)
hist=[]
for name in sorted(set(r["table"] for r in results)):
 rs=[r for r in results if r["table"]==name];union={}
 for r in rs:
  old=next(x for x in rc if x["table"]==name and x["step"]==r["step"])
  selected=set(r["paths"])
  for f in old["selected"]:
   if f["path"] in selected:union[f["sha256"]]=f["bytes"]
 hist.append({"table":name,"snapshots":len(rs),"separate_bytes":sum(r["recursive_closure_bytes"] for r in rs),"sha_union_bytes":sum(union.values()),"distinct":len(union)})
print("history",hist)
(root.parent/"results.json").write_text(json.dumps({"snapshots":results,"history":hist,"log_blocks":[{"table":k[0],"path":k[1],"blocks":v}for k,v in sorted(logs.items())]},indent=2)+"\n")
print("exact Hudi raw timeline / data and metadata file slice closure",len(results),"unique user data logs",len(logs))
