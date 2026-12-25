import pathlib,json,hashlib,numpy as np
p=pathlib.Path(__file__).resolve().parent;w=p.parent
row=json.loads((p/'projection.json').read_text())[0];a=np.fromfile(w/'netcdf932-canonical'/'ersstv5.nc.array',dtype=np.uint8).reshape(tuple(row['shape'])+(row['itemsize'],))
out=[]
# Full real monthly SST cubes; queries represent single-month maps, temporal point series, bounded regional time slices, multi-month strips.
for name,ext in [('full-map',(1,89,180)),('point-series',(624,1,1)),('year-region',(12,16,32)),('decade-point',(120,1,1)),('meridian',(1,89,1)),('latitude',(1,1,180)),('regional-month',(1,32,64)),('season-strip',(3,8,180)),('regional-history',(60,4,8)),('quarter-map',(3,89,180))]:
 for pos in range(3):
  start=tuple(0 if pos==0 else (n-e)//2 if pos==1 else n-e for n,e in zip(row['shape'],ext))
  b=a[tuple(slice(s,s+e)for s,e in zip(start,ext))].tobytes()
  out.append(dict(source=row['source'],name=f'{name}-{pos}',start=start,extent=ext,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
(p/'expected.json').write_text(json.dumps(out,indent=2)+'\n');print(len(out),'complete exact independently hashed SST selections')
