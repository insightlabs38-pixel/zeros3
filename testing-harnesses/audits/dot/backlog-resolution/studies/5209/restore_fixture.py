from pathlib import Path,PurePosixPath
import hashlib,json,zipfile,sys
out=Path('studies/5209/out');target=Path(sys.argv[1])/'scale_v3'
src=Path('fixtures/impala5072/iceberg_v3_row_lineage/data')
m=json.loads((out/'fixture-manifest.json').read_text())
a=out/'java-producer.zip'
def verified(b,r):assert len(b)==r['bytes'] and hashlib.sha256(b).hexdigest()==r['sha256'];return b
assert hashlib.sha256(a.read_bytes()).hexdigest()==m['archive_sha256']
def install(p,b):
 if p.exists():assert p.read_bytes()==b
 else:p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())=={r['path'] for r in m['files']}
 for r in m['files']:
  p=PurePosixPath(r['path']);assert not p.is_absolute() and '..' not in p.parts and (len(p.parts)==2 and p.parts[0] in ('data','metadata') or str(p)=='data-map.tsv')
  install(target/p,verified(z.read(str(p)),r))
bodies={r['path']:verified((src/r['path']).read_bytes(),r) for r in m['source_bodies']}
mapping=dict(l.split('\t') for l in (target/'data-map.tsv').read_text().splitlines());assert len(mapping)==m['mapped_data_files']==4126
for f,k in mapping.items():
 assert Path(f).name==f and k in bodies;install(target/'data'/f,bodies[k])
print('exact producer fixture',len(m['files']),'unique archived files,',len(mapping),'verified mapped files')
