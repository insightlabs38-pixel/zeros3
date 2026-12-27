import pathlib,zipfile,hashlib,json,shutil
import pyarrow as pa
from hudi import HudiTableBuilder,HudiReadOptions
D=pathlib.Path(__file__).resolve().parent
r=json.loads((D/'RESULTS.json').read_text())
fields=['id','cohort','arm','path','sha256','size','rev','state']
def digest(b):return hashlib.sha256(b).hexdigest()
def path(root,n):
 p=pathlib.PurePosixPath(n)
 if p.is_absolute() or '..' in p.parts:raise ValueError('outside archive root')
 q=(root/pathlib.Path(*p.parts)).resolve();q.relative_to(root.resolve());return q
def logical(root,ts):
 t=HudiTableBuilder.from_base_uri(str(root)).build()
 o=HudiReadOptions(projection=fields).with_as_of_timestamp(ts)
 rows=pa.Table.from_batches(t.read(o)).select(fields).sort_by('id').to_pylist()
 return len(rows),digest(json.dumps(rows,sort_keys=True,separators=(',',':')).encode())
for l in (D/'archives.sha256').read_text().splitlines():
 h,n=l.split();assert digest((D/n).read_bytes())==h
out=D/'replayed'
if out.exists():shutil.rmtree(out)
out.mkdir()
for kind,t in r['tables'].items():
 full=out/f'full-{kind}';full.mkdir()
 with zipfile.ZipFile(D/f'actual-hudi-{kind}.zip') as z:
  for n in z.namelist():
   q=path(full,n);q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(z.read(n))
 with zipfile.ZipFile(D/f'actual-hudi-captured-{kind}.zip') as z:
  m=json.loads(z.read('manifest.json'));assert set(m)=={p['name'] for p in t['phases']}
  for p in t['phases']:
   expected=(p['row_count'],p['row_sha256'])
   assert logical(full,p['requested'])==expected
   dest=out/kind/p['name'];dest.mkdir(parents=True)
   phase=m[p['name']];assert phase['requested']==p['requested']
   for n,v in phase['files'].items():
    b=z.read('blob/'+v['sha256']);assert digest(b)==v['sha256'] and len(b)==v['bytes']
    q=path(dest,n);q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(b)
   assert logical(dest,p['requested'])==expected
   print('exact archived Hudi replay',kind,p['name'],expected[0])
