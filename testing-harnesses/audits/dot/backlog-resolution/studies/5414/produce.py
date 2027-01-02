import pathlib,json,hashlib,numpy as np,netCDF4 as nc
root=pathlib.Path('/tmp/zs-nx5414');root.mkdir(exist_ok=True)
dst=pathlib.Path(__file__).parent/'out';base=dst.parent.parent
def sha(a):return hashlib.sha256(a).hexdigest()
m=json.loads((base/'studies/5383/out/manifest.json').read_text()) if (base/'studies/5383/out/manifest.json').exists() else json.loads((base/'5383/out/manifest.json').read_text())
pins={x['name']:x['sha256'] for x in json.loads((base/'5292/out/originals.json').read_text())}
rows=[]
with (root/'holdout.bin').open('wb') as f:
 for name,variables in [('pydata-xarray-data-air_temperature.nc',['air']),('pydata-xarray-data-eraint_uvz.nc',['z','u','v'])]:
  path=pathlib.Path('/tmp/zs-netcdf5292-originals')/name
  assert sha(path.read_bytes())==pins[name]
  with nc.Dataset(path) as d:
   d.set_auto_maskandscale(False)
   for field in variables:
    raw=np.ascontiguousarray(d[field][...],dtype='<i2').tobytes()
    n=len(raw)//65536; excluded={x['page']for x in m['rows'] if x['family']=='weather-air'} if field=='air' else set()
    candidates=[i for i in range(n) if i not in excluded]
    select=sorted({candidates[i*(len(candidates)-1)//15] for i in range(16)}) if len(candidates)>16 else candidates
    for i in select:
     b=raw[i*65536:(i+1)*65536];at=f.tell();f.write(b)
     rows.append(dict(family='held-'+field,page=i,offset=at,size=len(b),sha256=sha(b),width=2))
 (root/'holdout.bin').flush() if False else None
manifest=dict(payload_sha=sha((root/'holdout.bin').read_bytes()),rows=rows)
(dst/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
print('disjoint pages',len(rows),manifest['payload_sha'])
