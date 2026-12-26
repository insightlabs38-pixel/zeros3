import pathlib,json,tempfile,hashlib,inspect,collections
import pyarrow as pa
from deltalake import DeltaTable
from closure import plan,copy,actions,safe_relative,dv_file
from produce import digest
root=pathlib.Path(__file__).parent;data=root/"data"
manifest=json.loads((data/"producer-receipts.json").read_text())
expected=manifest["snapshots"]+json.loads((data/"controlled-receipts.json").read_text())
results=[]
def value(p):return p.stat().st_size
def absolute_to_relative(root,uri):return str(pathlib.Path(uri).relative_to(root))
for v in expected:
 source=data/v["table"];version=v["version"]
 state,paths,cp=plan(source,version)
 genesis,gpaths,_=plan(source,version,True)
 assert state.digest()==genesis.digest(),(v["table"],version,cp,state.digest(),genesis.digest())
 actual={absolute_to_relative(source,x) for x in v["file_uris"]}
 assert set(state.live)==actual,(v["table"],version,set(state.live)^actual)
 with tempfile.TemporaryDirectory(prefix="zs-delta-closure-") as tmp:
  dest=pathlib.Path(tmp);copy(source,dest,paths)
  dt=DeltaTable(str(dest),version=version);t=dt.to_pyarrow_table(engine="datafusion")
  assert len(t)==v["rows"] and digest(t)==v["digest"],(v["table"],version,len(t),v["rows"])
  assert set(absolute_to_relative(dest,x) for x in dt.file_uris())==actual
 vals={"table":v["table"],"version":version,"checkpoint":cp,"files":len(paths),"active":len(actual),"closure_bytes":sum(value(source/p) for p in paths),"genesis_bytes":sum(value(source/p) for p in gpaths),"rows":v["rows"],"state":state.digest(),"source_data_digest":v["digest"],"paths":sorted(paths)}
 results.append(vals);print(v["table"],version,"checkpoint",cp,"bytes",vals["closure_bytes"],"genesis",vals["genesis_bytes"],"rows",v["rows"])
 if v["table"]=="v2-feature":
  assert cp==version and any("_sidecars/" in p for p in paths),paths
 if v["table"]=="dv-state":
  dps={dv_file(a["deletionVector"]) for a in state.live.values() if a.get("deletionVector")};dps.discard(None)
  assert len(dps)==(1 if version==5 else 2)
  assert dps.issubset(paths)
  print("actual shared DV physical files and live descriptors",dps,sum(bool(a.get("deletionVector")) for a in state.live.values()))
history=[]
for name,versions in [("classic",[1,2,3,4]),("dv",[2,3,4]),("dv-state",[4,5,6])]:
 source=data/name;plans=[plan(source,v)[1] for v in versions];union=set.union(*plans)
 # For classic CDF, preserve the exact raw intervening commit files and
 # explicit CDC bodies, and prior snapshot active files as necessary.
 if name=="classic":
  for v in range(2,5):
   p=source/"_delta_log"/f"{v:020}.json";union.add(str(p.relative_to(source)))
   for a in actions(p):
    if "cdc" in a:union.add(safe_relative(a["cdc"]["path"]))
 with tempfile.TemporaryDirectory(prefix="zs-delta-history-") as tmp:
  dest=pathlib.Path(tmp);copy(source,dest,union)
  for v in versions:
   want=next(x for x in expected if x["table"]==name and x["version"]==v) if name!="dv-state" or v!=4 else next(x for x in expected if x["table"]=="dv" and x["version"]==4)
   actual=DeltaTable(str(dest),version=v).to_pyarrow_table(engine="datafusion")
   assert len(actual)==want["rows"] and digest(actual)==want["digest"]
  if name=="classic":
   def cdf(p):
    t=DeltaTable(str(p));stream=t.load_cdf(starting_version=2,ending_version=4)
    vals=pa.RecordBatchReader.from_stream(stream).read_all()
    col=zip(vals["row_id"].to_pylist(),vals["line"].to_pylist(),vals["size"].to_pylist(),vals["part"].to_pylist(),vals["_change_type"].to_pylist(),vals["_commit_version"].to_pylist(),strict=True)
    return collections.Counter(col)
   a,b=cdf(source),cdf(dest);assert a==b
   print("actual change feed rows exact",sum(a.values()))
 before=sum(sum(value(source/p) for p in ps) for ps in plans);after=sum(value(source/p) for p in union)
 history.append({"table":name,"versions":versions,"separate_snapshot_bytes":before,"union_bytes":after,"files":len(union)})
 print("history",history[-1])
# Full checkpoint can be used after prior commits are absent; a gap after a
# selected checkpoint cannot be silently accepted. This is an isolated copy.
source=data/"classic";_,paths,cp=plan(source,4)
with tempfile.TemporaryDirectory(prefix="zs-delta-gap-") as tmp:
 dest=pathlib.Path(tmp);copy(source,dest,paths)
 assert cp==4 and not (dest/"_delta_log"/"00000000000000000000.json").exists()
 a=DeltaTable(str(dest),version=4).to_pyarrow_table(engine="datafusion")
 assert len(a)==21550
 try:plan(dest,3);raise AssertionError("earlier unavailable version accepted")
 except ValueError:pass
(root/"results.json").write_text(json.dumps({"snapshots":results,"history":history},indent=2)+"\n")
print("all retained exact data and relocation receipts passed",len(results))
