import pathlib,json,hashlib,numpy as np,zarr
d=pathlib.Path(__file__).parent;fx=json.loads((d/'fixture.json').read_text())['arrays'];seen=set()
def digest(a):
 a=np.asarray(a);return hashlib.sha256(a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')).hexdigest()
for rec in sorted(d.glob('native-*.receipt.json')):
 info=json.loads(rec.read_text());p=pathlib.Path(str(rec).removesuffix('.receipt.json'));phase=info['phase']
 direct=zarr.open_group(str(p),mode='r',use_consolidated=False);con=zarr.open_group(str(p),mode='r',use_consolidated=True)
 for k,q in fx.items():
  expected='grow' if phase=='grow' and k!='keep' else 'shrink' if phase=='shrink' and k=='nested/gzip-f' else 'old'
  shape=q['grow'] if expected=='grow' else q['shrink'] if expected=='shrink' else q['shape']
  for g in (direct,con):
   a=g[k];assert list(a.shape)==shape,(k,phase,a.shape,shape)
   if k=='huge':
    for r in q['regions'][expected]:
     sel=tuple(slice(*map(int,s.split(':'))) for s in r['region'].split(','));assert digest(a[sel])==r['sha256'],(k,r)
   else:
    want=q['grown_sha'] if expected=='grow' else q['shrink_sha'] if expected=='shrink' else q['old_sha'];assert digest(a[...])==want,(k,phase)
 nested=zarr.open_group(str(p/'nested'),mode='r',use_consolidated=True);assert list(nested['gzip-f'].shape)==list(direct['nested/gzip-f'].shape)
 seen.add(phase);print('actual external direct and all consolidation exact',p.name,phase,flush=True)
assert seen=={'shrink','grow'}
