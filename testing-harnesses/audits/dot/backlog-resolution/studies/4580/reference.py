"""Independent whole ordinary namespace and all selected named streams from original NTFS volumes."""
import contextlib,io,json,pathlib,sys,hashlib
public=sys.argv[1];sparse=sys.argv[2] if len(sys.argv)>2 else str(pathlib.Path(public).parent/'zs-ntfs4544');sha=lambda b:hashlib.sha256(b).hexdigest();src=pathlib.Path('studies/4555/reference.py').read_text()
# Add independent exact stream inventory to the existing original directory walk.
old="a=next(x for x in childAttrs if x['typ']==0x80 and x['name']=='');z=stream(a,0,a['size']);row.update(bytes=len(z),sha=sha(z))"
new=old+";row['streams']=[dict(name=a['name'],size=a['size'],sha=sha(stream(a,0,a['size']))) for a in childAttrs if a['typ']==0x80]"
assert src.count(old)==1;src=src.replace(old,new)
sys.argv=['studies/4555/reference.py',public];buf=io.StringIO()
with contextlib.redirect_stdout(buf):exec(compile(src,'studies/4555/reference.py','exec'),{})
q=json.loads(buf.getvalue());rows=[]
for r in q['rows']:
 seen=set();streams=[]
 for x in r['entries']:
  if x['directory'] or x['reparse'] or x['inode'] in seen:continue
  seen.add(x['inode']);streams.extend(dict(inode=x['inode'],parent=x['parent'],path=x['path'],seq=x['seq'],**a) for a in x['streams'])
 rows.append(dict(set='public',file=r['file'],fileSHA=r['fileSHA'],entries=len(r['entries']),opaque=sum(x['reparse'] for x in r['entries']),streams=streams))
for st,ref in [(4540,4541),(4542,4543),(4544,4545),(4550,4551)]:
 meta=json.load(open(f'studies/{st}/out/result.json'))['rows'];physical=json.load(open(f'studies/{ref}/out/result.json'))['rows']
 if st==4544:
  # Sparse fixture was derived from the full first root, not a one-file image.
  # Independently re-read all unchanged streams from the new original, against
  # their old externally verified exact digests, alongside the extended file.
  prior=json.load(open('studies/4540/out/result.json'))['rows'][0]
  source=pathlib.Path('studies/4545/reference.py').read_text()
  expr="json.load(open('studies/4544/out/result.json'))['rows']"
  assert source.count(expr)==1
  source=source.replace(expr,"[dict(r,files=r['files']+[x for x in json.load(open('studies/4540/out/result.json'))['rows'][0]['files'] if x['name']!='tiny.txt']) for r in "+expr+"]")
  sys.argv=['studies/4545/reference.py',sparse];buf=io.StringIO()
  with contextlib.redirect_stdout(buf):exec(compile(source,'studies/4545/reference.py','exec'),{})
  physical=json.loads(buf.getvalue())['rows']

 for a,b in zip(meta,physical):
  assert a['fileSHA']==b['fileSHA'];out=[]
  for x in b['records']:
   for y in x['streams']:
    out.append(dict(inode=x['inode'],parent=5,path='/'+x['name'],name=y['name'],size=y['size'],sha=y['sha']))
  rows.append(dict(set=str(st),file=a['file'],fileSHA=a['fileSHA'],entries=len(b['records']),opaque=0,streams=out))
print(json.dumps(dict(rows=rows,volumes=len(rows),streams=sum(len(x['streams']) for x in rows),logicalBytes=sum(y['size'] for x in rows for y in x['streams']),opaque=sum(x['opaque'] for x in rows)),separators=(',',':')))
