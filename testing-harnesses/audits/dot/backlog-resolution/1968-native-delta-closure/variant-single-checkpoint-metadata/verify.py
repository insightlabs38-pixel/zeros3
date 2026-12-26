import pathlib,json
from deltalake import DeltaTable
from produce import digest
base=pathlib.Path("/tmp/zs-resume/studies/1963")
prior=json.loads((base/"results.json").read_text())["snapshots"]
expected={(r["table"],r["version"]):(r["rows"],r["source_data_digest"]) for r in prior}
expected["multipart-complete",4]=expected["classic",4]
expected["dv-checkpoint",6]=expected["dv-state",6]
out=pathlib.Path(__file__).parent.parent/"out/extracted"
rows=[]
for p in sorted(out.iterdir()):
 name,v=p.name.rsplit("-v",1);v=int(v)
 want=expected[name,v]
 t=DeltaTable(str(p),version=v).to_pyarrow_table(engine="datafusion")
 assert (len(t),digest(t))==want,(name,v,len(t),want)
 rows.append((name,v,len(t),digest(t)));print(rows[-1])
assert len(rows)==5
print("all five exact native file-tree materializations read by independent Delta reader")
