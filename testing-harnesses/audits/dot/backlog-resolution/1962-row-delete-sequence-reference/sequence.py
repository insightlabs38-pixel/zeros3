import pathlib,json,hashlib,struct,zlib,collections
from dataclasses import dataclass
import pyarrow as pa, pyarrow.parquet as pq
from pyroaring import BitMap64
from fastavro import reader,writer
root=pathlib.Path(__file__).parent;out=root/"data"
prior=pathlib.Path("/tmp/zs-resume/studies/1959/data")
phys=pathlib.Path("/tmp/zs-resume/studies/1936/data")
av=pathlib.Path("/tmp/zs-resume/studies/1961/data/plain")
fixtures={r["Name"]:r for r in json.loads((prior/"manifest.json").read_text()) if r["ParquetBytes"] and r["Count"]}
names=["actual-major","actual-near","stable-edit"]
@dataclass(frozen=True)
class Source:
 path:str;spec:int;part:tuple;seq:int;rows:tuple
@dataclass
class Delete:
 name:str;kind:str;spec:int;part:tuple;seq:int;positions:dict;values:frozenset=frozenset()
def getdv(name):
 b=(prior/(name+".native.dv")).read_bytes()
 assert struct.unpack_from(">I",b)[0]==len(b)-8 and zlib.crc32(b[4:-4])==struct.unpack_from(">I",b,len(b)-4)[0]
 return BitMap64.deserialize(b[8:-4])
def positions(name):
 return list(getdv(name))
def loadrows(name):
 t=pq.read_table(phys/(name+"-old.parquet"))
 return tuple(zip(t["line"].to_pylist(),t["size"].to_pylist(),strict=True))
A=Source(fixtures[names[0]]["Path"],1,("A",),1,loadrows(names[0]))
B=Source(fixtures[names[1]]["Path"],1,("A",),2,loadrows(names[1]))
C=Source(fixtures[names[2]]["Path"],2,("B",),3,loadrows(names[2]))
ss=[A,B,C]
path_to_name={x.path:n for x,n in zip(ss,names)}
# Physical Parquet position-delete producer uses reserved field IDs.
schema=pa.schema([pa.field("file_path",pa.string(),nullable=False,metadata={b"PARQUET:field_id":b"2147483546"}),pa.field("pos",pa.int64(),nullable=False,metadata={b"PARQUET:field_id":b"2147483545"})])
def pos_file(name,spec,part,seq,by):
 rows=sorted((p,i) for p,rs in by.items() for i in rs)
 path=out/(name+".parquet")
 pq.write_table(pa.Table.from_pylist([{"file_path":p,"pos":i} for p,i in rows],schema=schema),path,compression="zstd")
 x=pq.read_table(path);assert list(zip(x["file_path"].to_pylist(),x["pos"].to_pylist()))==rows
 m=collections.defaultdict(BitMap64)
 for p,i in rows:m[p].add(i)
 return Delete(name,"position",spec,part,seq,dict(m))
legacy=pos_file("shared-legacy",1,("A",),2,{A.path:positions(names[0])[:127],B.path:positions(names[1])[:251]})
too_old=pos_file("old-C",2,("B",),2,{C.path:positions(names[2])[:17]})
equal_seq=pos_file("equal-seq-C",2,("B",),3,{C.path:positions(names[2])[:53]})
other_partition=pos_file("wrong-partition",1,("wrong",),8,{A.path:positions(names[0])[:63]})
other_spec=pos_file("wrong-spec",9,("A",),8,{B.path:positions(names[1])[-79:]})
dvA=Delete("actual-v3-A","dv",1,("A",),3,{A.path:getdv(names[0])})
dvB=Delete("actual-v3-B","dv",1,("A",),2,{B.path:getdv(names[1])})
# Equality subset proven by actual typed rows and producer output.
eq_schema=pa.schema([pa.field("line",pa.binary(),nullable=False,metadata={b"PARQUET:field_id":b"1"})])
vals=frozenset([B.rows[5][0],C.rows[1000][0]])
eq_path=out/"equality.parquet";pq.write_table(pa.Table.from_pylist([{"line":v} for v in sorted(vals)],schema=eq_schema),eq_path,compression="zstd")
assert frozenset(pq.read_table(eq_path)["line"].to_pylist())==vals
eq=Delete("global-equality","equality",0,(),3,{},vals)
def applicable(d,s):
 # Position deletes and DVs include same data sequence; equality is strict.
 if d.kind=="equality":return s.seq<d.seq and (not d.part or (s.spec,s.part)==(d.spec,d.part))
 return s.seq<=d.seq and (s.spec,s.part)==(d.spec,d.part) and s.path in d.positions
def naive(s,ds):
 dv=[d for d in ds if d.kind=="dv" and applicable(d,s)]
 assert len(dv)<=1
 out=[]
 for i,(line,size) in enumerate(s.rows):
  deleted=False
  for d in ds:
   if not applicable(d,s):continue
   if d.kind=="position" and dv:continue
   if d.kind=="equality":deleted|=line in d.values
   else:deleted|=i in d.positions[s.path]
  if not deleted:out.append((line,size))
 return tuple(out)
def indexed(s,ds):
 by=collections.defaultdict(list);eq=[]
 for d in ds:
  if d.kind=="equality":eq.append(d)
  else:
   for p in d.positions:by[d.spec,d.part,p].append(d)
 candidate=[d for d in by[s.spec,s.part,s.path] if d.seq>=s.seq]
 dv=[d for d in candidate if d.kind=="dv"]
 if len(dv)>1:raise ValueError("duplicate current DV")
 older=BitMap64()
 for d in candidate:
  if d.kind=="position":older|=d.positions[s.path]
 if dv:
  m=dv[0].positions[s.path]
  if not older.issubset(m):raise ValueError("DV did not subsume prior applicable position rows")
 else:m=older
 if m and m.max()>=len(s.rows):raise ValueError("outside data file")
 eqkeys=frozenset().union(*(d.values for d in eq if applicable(d,s)))
 return tuple(v for i,v in enumerate(s.rows) if i not in m and v[0] not in eqkeys)
def digest(rows):
 h=hashlib.sha256()
 for a,b in rows:h.update(struct.pack("<I",len(a)));h.update(a);h.update(struct.pack("<i",b))
 return h.hexdigest()
results=[]
scenarios={"v2-legacy":[legacy,too_old,equal_seq,other_partition,other_spec],"v3-upgrade-A":[legacy,too_old,equal_seq,other_partition,other_spec,dvA],"same-sequence-B":[legacy,too_old,equal_seq,other_partition,other_spec,dvA,dvB],"v3-equality":[legacy,too_old,equal_seq,other_partition,other_spec,dvA,dvB,eq]}
for scenario,ds in scenarios.items():
 for s in ss:
  a=naive(s,ds);b=indexed(s,ds);assert a==b
  results.append(dict(scenario=scenario,file=path_to_name[s.path],rows=len(s.rows),retained=len(b),deleted=len(s.rows)-len(b),digest=digest(b)))
# The actual external AVRO stores explicit data and delete sequence. Added
# entries may inherit a null; existing entries must not silently inherit.
def inherit(ent,seq):
 if ent["status"]==2:return None
 s=ent["sequence_number"]
 if s is None:
  if ent["status"]!=1:raise ValueError("missing original sequence")
  return seq
 return s
with (av/"snap2.avro").open("rb") as f:ml=list(reader(f))
avro_receipts=[]
for m in ml:
 file=av/pathlib.PurePosixPath(m["manifest_path"]).name
 with file.open("rb") as f:
  rr=reader(f);entries=list(rr);sch=rr.writer_schema;meta={k:v for k,v in rr.metadata.items() if k not in ("avro.codec","avro.schema")}
 for v in entries:assert inherit(v,m["sequence_number"])==m["sequence_number"]
 # Physically emit actual inherited-null variant with independent Avro writer.
 e=dict(entries[0]);e["sequence_number"]=None
 p=out/(file.stem+"-inherit.avro")
 with p.open("wb") as f:writer(f,sch,[e],codec="null",metadata=meta,sync_marker=hashlib.sha256(p.name.encode()).digest()[:16])
 with p.open("rb") as f:actual=list(reader(f))[0]
 assert inherit(actual,m["sequence_number"])==m["sequence_number"]
 bad=dict(actual,status=0)
 try:inherit(bad,m["sequence_number"]);raise AssertionError("existing entry inherited null")
 except ValueError:pass
 avro_receipts.append({"path":str(p.name),"seq":m["sequence_number"],"sha":hashlib.sha256(p.read_bytes()).hexdigest()})
# Negative independent subsumption case: replace valid DV with an exact smaller
# set which is not a superset of the already applicable old rows.
incomplete=Delete("incomplete","dv",1,("A",),3,{A.path:BitMap64([positions(names[0])[-1]])})
try:indexed(A,[legacy,incomplete]);raise AssertionError("missing old position")
except ValueError:pass
assert next(r for r in results if r["scenario"]=="v3-upgrade-A" and r["file"]==names[1])["deleted"]==251
assert next(r for r in results if r["scenario"]=="same-sequence-B" and r["file"]==names[1])["deleted"]==1024
assert next(r for r in results if r["scenario"]=="v3-equality" and r["file"]==names[2])["deleted"]==53
physical=[{"file":p.name,"bytes":p.stat().st_size,"sha256":hashlib.sha256(p.read_bytes()).hexdigest()} for p in sorted(out.iterdir())]
(root/"results.json").write_text(json.dumps({"cases":results,"avro":avro_receipts,"physical":physical},indent=2)+"\n")
print(json.dumps(results,indent=2));print("all actual row multiset and physical sequence receipts exact")
