import json,pathlib,shutil,os
p=pathlib.Path(__file__).parent
src=pathlib.Path("/tmp/zs-resume/studies/1963")
dst=p/"v2-feature"
shutil.copytree(src/"data/v2-feature",dst,copy_function=os.link)
wrapper=next((dst/"_delta_log").glob("*.checkpoint.*.json"))
rows=wrapper.read_bytes().splitlines(keepends=True)
matches=[i for i,x in enumerate(rows) if "checkpointMetadata" in json.loads(x)]
assert len(matches)==2 and rows[matches[0]]==rows[matches[1]]
removed=rows.pop(matches[1]);wrapper.unlink();wrapper.write_bytes(b"".join(rows))
prior=json.loads((src/"results.json").read_text())
r=next(x for x in prior["snapshots"] if x["table"]=="v2-feature")
assert r["version"]==5
r["closure_bytes"]-=len(removed)
(p/"corrected-results.json").write_text(json.dumps(prior,indent=2)+"\n")
print("removed duplicate metadata row",len(removed),"bytes; retained identical source data/sidecars")
