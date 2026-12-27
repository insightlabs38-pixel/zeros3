from pathlib import Path
import json,hashlib,math,functools,numpy as np,pandas as pd,zarr,fsspec
p=Path(__file__).parent;root=p/'mixed-parquet';cat=json.loads((p/'mixed-catalog.json').read_text())['refs'];fix=json.loads((p.parent/'2117'/'fixture.json').read_text())
fs=fsspec.filesystem('reference',fo=str(root),remote_protocol='file');m=fs.references
meta=json.loads(cat['sparse/.zarray']);grid=[math.ceil(x/y) for x,y in zip(meta['shape'],meta['chunks'])]
missing=next('sparse/'+'.'.join(map(str,np.unravel_index(i,grid))) for i in range(math.prod(grid)) if 'sparse/'+'.'.join(map(str,np.unravel_index(i,grid))) not in cat)
rec,ri,_=m._key_to_record(missing);v=m.open_refs('sparse',rec);path=v['path'][ri];raw=v['raw'][ri]
print('actual missing sparse physical parquet row',missing,'path',repr(path),type(path).__name__,'raw',repr(raw),type(raw).__name__,'pd.isna',pd.isna(path),pd.isna(raw))
try:
 print('unmodified mapper result',m[missing])
except Exception as e:print('unmodified mapper exception',type(e).__name__,str(e))
orig=m.open_refs
@functools.lru_cache(maxsize=128)
def normalized(field,record):
 r=orig(field,record)
 if r is None:return None
 out=dict(r)
 for key in ['path','raw']:
  if key in out:
   a=np.asarray(out[key],dtype=object).copy();a[pd.isna(a)]=None;out[key]=a
 return out
m.open_refs=normalized
try:
 m[missing]
except KeyError:print('normalized mapper preserves legitimate missing reference')
else:raise AssertionError('missing reference not absent')
# Zarr's async adapter may recreate the filesystem and lose this instance
# normalization. Preserve that failed direct test; independently use the
# actual normalized synchronous mapper to materialize only genuine keys.
try:
 fs.cat_file(missing)
except (KeyError,FileNotFoundError):print('normalized synchronous reader treats sparse absent key as missing')
else:raise AssertionError('missing file returned')
import shutil
out=p/'normalized-materialized'
if out.exists():shutil.rmtree(out)
for k in sorted(cat):
 f=out/k;f.parent.mkdir(parents=True,exist_ok=True);f.write_bytes(fs.cat_file(k))
g=zarr.open_group(str(out),mode='r',zarr_format=2)
for name,q in fix['arrays'].items():
 a=g[name];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert hashlib.sha256(v.tobytes()).hexdigest()==q['sha256']
 print('normalized synchronous materialized external exact',name)
print('Fsspec',fsspec.__version__,'pandas',pd.__version__,'no producer files modified')
