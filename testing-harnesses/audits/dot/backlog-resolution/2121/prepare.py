import pathlib,json,hashlib,base64,shutil,numpy as np,zarr
from zarr.codecs.numcodecs import Shuffle,Zlib
p=pathlib.Path(__file__).parent;s=p.parent/'2117';h5=(s/'actual.h5').read_bytes();fix=json.loads((s/'fixture.json').read_text());assert hashlib.sha256(h5).hexdigest()==fix['source_sha256']
for root in [p/'v2',p/'v3']:
 if root.exists():shutil.rmtree(root)
cat=json.loads((s/'native-catalog.json').read_text())['refs']
for key,v in cat.items():
 f=p/'v2'/key;f.parent.mkdir(parents=True,exist_ok=True)
 if isinstance(v,list):b=h5[v[1]:v[1]+v[2]]
 elif isinstance(v,str):b=base64.b64decode(v[7:]) if v.startswith('base64:') else v.encode()
 else:b=json.dumps(v,separators=(',',':')).encode()
 f.write_bytes(b)
g2=zarr.open_group(str(p/'v2'),mode='r',zarr_format=2)
g3=zarr.open_group(str(p/'v3'),mode='w',zarr_format=3)
# Actual modern NumCodecs extension producers on the same real weather arrays.
g3.create_array('v3-zlib',data=g2['gzip'][...],chunks=(17,10,13),compressors=[Zlib(level=3)])
g3.create_array('v3-shuffle-zlib',data=g2['shuffle'][...],chunks=(16,8,16),compressors=[Shuffle(elementsize=2),Zlib(level=4)])
g3.create_array('v3-big-shuffle-zlib',data=g2['raw'][...],chunks=(16,8,16),serializer=zarr.codecs.BytesCodec(endian='big'),compressors=[Shuffle(elementsize=2),Zlib(level=4)])
rows={};files=[]
def raw(v):return np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
for fmt,group in [('v2',g2),('v3',g3)]:
 for name,a in group.arrays():
  v=np.array(a[...],copy=True);b=raw(v);orig=hashlib.sha256(b).hexdigest()
  if fmt=='v2':assert orig==fix['arrays'][name]['sha256']
  u=np.full((2,2,3),17,dtype=v.dtype);v[1:3,2:4,3:6]=u
  metadata=p/fmt/name/('.zarray' if fmt=='v2' else 'zarr.json')
  rows[fmt+'/'+name]={'original_sha256':orig,'updated_sha256':hashlib.sha256(raw(v)).hexdigest(),'bytes':len(b),'update_hex':raw(u).hex(),'metadata':json.loads(metadata.read_text())}
 for f in sorted((p/fmt).rglob('*')):
  if f.is_file():files.append({'path':str(f.relative_to(p)),'bytes':f.stat().st_size,'sha256':hashlib.sha256(f.read_bytes()).hexdigest()})
(p/'fixture.json').write_text(json.dumps({'arrays':rows,'files':files,'zarr':zarr.__version__},indent=2)+'\n')
print('actual v2 and v3 extension arrays',len(rows),'files',len(files))
for k,v in rows.items(): print(k,v['metadata'].get('filters',v['metadata'].get('codecs')))
