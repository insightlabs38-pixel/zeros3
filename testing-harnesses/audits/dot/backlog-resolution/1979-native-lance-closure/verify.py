import pathlib,json,lance,sys
p=pathlib.Path('/tmp/zs-resume/studies/1975');sys.path.insert(0,str(p))
from digest import digest
r=json.loads((p/'results.json').read_text())['snapshots']+json.loads((p/'bitmap-results.json').read_text())
expect={(x['case'],x['version']):x for x in r};d=pathlib.Path(__file__).parent/'out/extracted'
for q in sorted(d.iterdir()):
 name,v=q.name.rsplit('-v',1);v=int(v);x=expect[name,v];ds=lance.dataset(str(q),version=v);t=ds.to_table(with_row_id=True);assert len(t)==x['rows'] and digest(t)==x['digest']
 if name!='bitmap-control':
  a=ds.to_table(columns=['id','size'],filter='size > 40 AND size < 80',use_scalar_index=True);b=ds.to_table(columns=['id','size'],filter='size > 40 AND size < 80',use_scalar_index=False);assert a.sort_by('id').equals(b.sort_by('id'))
 if any(i['name']=='vec_index' for i in x['indices']):
  args=dict(columns=['id'],nearest={'column':'vec','q':[0.1]*8,'k':10,'nprobes':4})
  a=ds.to_table(**args);b=lance.dataset(str(p/'data'/name),version=v).to_table(**args);assert a.equals(b)
 print(name,v,len(t),digest(t))
assert len(list(d.iterdir()))==7
print("seven exact native Lance selected trees independently read with matching rows, row IDs and indexed queries")
