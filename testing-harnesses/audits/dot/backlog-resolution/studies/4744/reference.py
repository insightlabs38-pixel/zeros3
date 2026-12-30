import json,pathlib,sys
sys.path.insert(0,str(pathlib.Path('studies/4739').resolve()))
from reference import Stats, readmeta,sha
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4717/out/source.json'))['rows'];cat=json.load(open('studies/4737/out/reference.json'))['rows'];out=[]
for a,c in zip(src,cat):
 assert a['profile']==c['profile'];z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA']; tables=[]
 for e in c['entries']:
  if e['kind']!=1:continue
  p=e['tablePointer'];b=readmeta(z,p['pointer'],p['offset']);r=Stats(b)
  try:
   q=r.table(e['columns']);groups=q.get('groups',[])
   if groups:
    assert sum(g['count'] for g in groups)==e['totalRows'];assert all(len(g['dataPointers'])==len(e['columns']) for g in groups)
    ext=a[e['name']]; extgroups={}
    for s in ext:
     if s['column_path']=='[0]':extgroups[s['row_group_id']]=extgroups.get(s['row_group_id'],0)+s['count']
    assert [g['count'] for g in groups]==[v for k,v in sorted(extgroups.items())]
   tables.append(dict(table=e['name'],result=q))
  except (AssertionError,ValueError,KeyError) as ex:
   tables.append(dict(table=e['name'],unsupportedOffset=r.i,error=str(ex),nextBytes=b[r.i:r.i+24].hex()))
 out.append(dict(profile=a['profile'],tables=tables))
print(json.dumps(out,separators=(',',':')))
