import pathlib,shutil,tempfile,json,hashlib
import pyarrow.parquet as pq
from deltalake import DeltaTable
from closure import plan,copy
from produce import digest
src=pathlib.Path("/tmp/zs-resume/studies/1963/data/classic")
root=pathlib.Path(__file__).parent;data=root/"data"
state,paths,v=plan(src,4);assert v==4
cp="_delta_log/00000000000000000004.checkpoint.parquet"
tab=pq.read_table(src/cp);assert len(tab)>1
names=[f"_delta_log/00000000000000000004.checkpoint.{i:010}.{2:010}.parquet" for i in (1,2)]
full=data/"complete";copy(src,full,paths-{cp})
for i,p in enumerate(names):
 n=(len(tab)+1)//2
 f=full/p;f.parent.mkdir(parents=True,exist_ok=True)
 pq.write_table(tab.slice(i*n,n),f,compression="snappy")
real=DeltaTable(str(src),version=4).to_pyarrow_table(engine="datafusion")
current=DeltaTable(str(full),version=4).to_pyarrow_table(engine="datafusion")
assert len(real)==len(current)==21550 and digest(real)==digest(current)
a,p,cpv=plan(full,4);assert cpv==4 and a.digest()==state.digest() and set(names).issubset(p)
# Remove one part on a separate generated copy; no earlier log exists.
incomplete=data/"incomplete";copy(full,incomplete,p-{names[1]})
try:plan(incomplete,4);raise AssertionError("incomplete checkpoint completed")
except ValueError:pass
try:DeltaTable(str(incomplete),version=4);raise AssertionError("independent reader accepted incomplete checkpoint")
except Exception as e:
 if isinstance(e,AssertionError):raise
 independent_incomplete=type(e).__name__
# With exact prior checkpoint3 and commit4 retained, ignore current incomplete multipart.
fallback=data/"fallback";allfiles={str(x.relative_to(src)) for x in src.rglob("*") if x.is_file()};allfiles.discard(cp);allfiles.discard("_delta_log/_last_checkpoint")
copy(src,fallback,allfiles);(fallback/names[0]).parent.mkdir(exist_ok=True,parents=True);shutil.copyfile(full/names[0],fallback/names[0])
a,p,v=plan(fallback,4);assert v==3 and a.digest()==state.digest() and names[0] not in p
actual=DeltaTable(str(fallback),version=4).to_pyarrow_table(engine="datafusion")
assert digest(actual)==digest(real)
receipts=[dict(path=x,bytes=(full/x).stat().st_size,sha256=hashlib.sha256((full/x).read_bytes()).hexdigest()) for x in names]
out={"actual_rows":len(real),"digest":digest(real),"multipart":receipts,"complete_selected_version":cpv,"fallback_checkpoint":v,"independent_incomplete_error":independent_incomplete}
(root/"results.json").write_text(json.dumps(out,indent=2)+"\n")
print(json.dumps(out))
