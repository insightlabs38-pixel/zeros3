import pathlib,sys,json,csv,struct,hashlib,numpy as np,zarr
root=pathlib.Path(sys.argv[1]);store=pathlib.Path(sys.argv[2]);src=json.load(open('studies/4905/out/source.json'));sha=lambda b:hashlib.sha256(b).hexdigest();raw=(root/'oracle.csv').read_bytes();assert sha(raw)==src['sourceSHA'];g=zarr.open_group(str(store),mode='r');wire={};counts={}
for kind in ('float32','float16'):
 w=4 if kind=='float32' else 2
 for d in g[kind].group_keys():
  dim=int(d[1:]);ids=np.asarray(g[f'{kind}/{d}/ids'][:]);a=np.asarray(g[f'{kind}/{d}/values'][:]);assert a.shape==(len(ids),dim)
  for i,k in enumerate(ids):b=np.ascontiguousarray(a[i]).view(f'<u{w}').astype(f'>u{w}').tobytes();wire[int(k),kind]=struct.pack('>HH',dim,0)+b
 for k in np.asarray(g[f'{kind}/null_ids'][:]):wire[int(k),kind]=None
ids=np.asarray(g['sparse/ids'][:]);dims=np.asarray(g['sparse/dimensions'][:]);off=np.asarray(g['sparse/offsets'][:]);idx=np.asarray(g['sparse/indices'][:]);v=np.asarray(g['sparse/values'][:]);assert len(off)==len(ids)+1 and off[0]==0 and off[-1]==len(idx)==len(v)
for j,k in enumerate(ids):
 l,h=int(off[j]),int(off[j+1]);n=h-l;wire[int(k),'sparse']=struct.pack('>III',int(dims[j]),n,0)+idx[l:h].astype('>u4').tobytes()+v[l:h].view('<u4').astype('>u4').tobytes()
for k in np.asarray(g['sparse/null_ids'][:]):wire[int(k),'sparse']=None
rows=list(csv.reader(raw.decode().splitlines()))[1:];num=0
for r in rows:
 k=struct.unpack('>i',bytes.fromhex(r[1]))[0]
 for kind,e in zip(('float32','float16','sparse'),r[2:]):
  z=wire[k,kind];assert z is None if e=='-' else z==bytes.fromhex(e);num+=z is not None
assert len(wire)==len(rows)*3
print(json.dumps(dict(rows=len(rows),nonnull=num,nulls=len(wire)-num,arrays=len(src['arrays']),files=len(src['files']),elementsBytes=sum(a['bytes'] for a in src['arrays']),storedLogical=sum(f['sourceBytes'] for f in src['files']),maxSparseDim=int(dims.max())),separators=(',',':')))
