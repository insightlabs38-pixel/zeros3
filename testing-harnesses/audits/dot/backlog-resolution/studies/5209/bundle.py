from pathlib import Path
import hashlib,json,zipfile,sys
root=Path(sys.argv[1])/'scale_v3'
out=Path('studies/5209/out')
source=Path('fixtures/impala5072/iceberg_v3_row_lineage/data')
def rec(p,b):return dict(path=str(p),bytes=len(b),sha256=hashlib.sha256(b).hexdigest())
mapping=dict(l.split('\t') for l in (root/'data-map.tsv').read_text().splitlines())
assert len(mapping)==4126
bodies={k:(source/k).read_bytes() for k in sorted(set(mapping.values()))}
for f,k in mapping.items():assert (root/'data'/f).read_bytes()==bodies[k]
files=[root/'data-map.tsv',*sorted((root/'metadata').iterdir()),*sorted((root/'data').glob('eq*.parquet'))]
manifest=[rec(p.relative_to(root),p.read_bytes()) for p in files]
with zipfile.ZipFile(out/'java-producer.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
 for p in files:
  i=zipfile.ZipInfo(str(p.relative_to(root)),date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,p.read_bytes())
meta=dict(archive_sha256=hashlib.sha256((out/'java-producer.zip').read_bytes()).hexdigest(),files=manifest,source_bodies=[rec(k,b) for k,b in bodies.items()],mapped_data_files=len(mapping))
(out/'fixture-manifest.json').write_text(json.dumps(meta,indent=2,sort_keys=True)+'\n')
print(meta['archive_sha256'],len(files),len(mapping),sum(x['bytes'] for x in manifest))
