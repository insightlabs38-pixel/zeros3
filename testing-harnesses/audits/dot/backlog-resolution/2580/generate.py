import pathlib,json,hashlib,shutil,struct,numpy as np,tensorstore as ts
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2580')
row=next(r for r in json.loads((p.parent/'2564/fixtures.json').read_text()) if r['name']=='large-raw')
shutil.copytree(row['path'],d,dirs_exist_ok=True)
spec=dict(driver='n5',kvstore=dict(driver='file',path=str(d)+'/'))
a=ts.open(spec).result();orig=a.read().result();target=(127,*orig.shape[1:])
a.resize(exclusive_max=target,expand_only=False,resize_metadata_only=True).result()
f=d/'1/0/0';raw=f.read_bytes();mode,rank=struct.unpack_from('>HH',raw);old=struct.unpack_from('>'+'I'*rank,raw,4);assert mode==0 and old==(64,25,53)
h=4+4*rank;data=np.frombuffer(raw[h:],dtype='>i2').reshape(old,order='F')[:63,:,:]
f.write_bytes(struct.pack('>HHIII',0,3,63,25,53)+data.tobytes(order='F'))
r=ts.open(spec).result();actual=r.read().result();assert np.array_equal(actual,orig[:127])
sha=lambda b:hashlib.sha256(b).hexdigest()
queries=[]
for kind,sel in [('full',(slice(0,127),slice(0,25),slice(0,53))),('point',(slice(100,101),slice(12,13),slice(27,28))),('edge',(slice(124,127),slice(22,25),slice(50,53))),('step',(slice(1,127,3),slice(0,25,3),slice(0,53,3)))]:
 got=r[sel].read().result();assert np.array_equal(got,actual[sel]);queries.append(dict(kind=kind,region=','.join(f'{s.start}:{s.stop}:{s.step or 1}'for s in sel),sha=sha(np.ascontiguousarray(got).tobytes()),shape=list(got.shape)))
files={}
for f in d.rglob('*'):
 if f.is_file():
  b=f.read_bytes();files[f.relative_to(d).as_posix()]=dict(bytes=len(b),sha=sha(b))
receipt=dict(name='large-raw-trimmed',stage=0,path=str(d),shape=list(actual.shape),dtype=str(actual.dtype),files=files,queries=queries)
(p/'fixtures.json').write_text(json.dumps([receipt],indent=1)+'\n')
print('actual trimmed source',old,'->',(63,25,53),'bytes',len(raw),'->',files['1/0/0']['bytes'],'queries',len(queries))
