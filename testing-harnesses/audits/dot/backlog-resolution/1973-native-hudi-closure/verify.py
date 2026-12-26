import pathlib,json
from hudi import HudiTable
from produce import digest,data
root=pathlib.Path('/tmp/zs-resume/studies/1969/data')
r=json.loads((root/'producer-receipts.json').read_text())['snapshots']
expected={f"{x['table']}-{x['step']}":(x['rows'],x['digest']) for x in r}
out=pathlib.Path(__file__).parent/'out/extracted'
for p in sorted(out.iterdir()):
 rows=data(HudiTable(str(p)));ans=len(rows),digest(rows)
 assert ans==expected[p.name],(p.name,ans,expected[p.name]);print(p.name,*ans)
assert len(list(out.iterdir()))==7
print("all seven native current pinned table copies independently read exact Hudi logical rows")
