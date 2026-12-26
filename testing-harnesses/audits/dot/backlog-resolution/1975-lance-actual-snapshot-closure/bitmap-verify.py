import pathlib,shutil,tempfile,hashlib,json,lance
from closure import parse,root
from digest import digest
p=pathlib.Path(__file__).parent;table=root/'bitmap-control';rows=[]
for v in (1,2):
 a=parse(table,v);ds=lance.dataset(str(table),version=v);t=ds.to_table(with_row_id=True)
 with tempfile.TemporaryDirectory(prefix='zs-lance-bitmap-') as tmp:
  dst=pathlib.Path(tmp)
  for n in a['paths']:
   q=dst/n;q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(table/n,q)
  b=lance.dataset(str(dst),version=v).to_table(with_row_id=True);assert b.equals(t)
 a.update(case='bitmap-control',rows=len(t),digest=digest(t),receipt={n:dict(bytes=(table/n).stat().st_size,sha256=hashlib.sha256((table/n).read_bytes()).hexdigest()) for n in a['paths']})
 print(v,len(t),a['deletions']);rows.append(a)
assert rows[1]['deletions'][0]['count']==42857
(p/'bitmap-results.json').write_text(json.dumps(rows,indent=2)+'\n')
