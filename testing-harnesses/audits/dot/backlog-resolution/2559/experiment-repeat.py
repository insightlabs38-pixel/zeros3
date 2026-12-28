import pathlib,json,hashlib,struct,shutil,gzip,numpy as np,tensorstore as ts
p=pathlib.Path(__file__).parent;src=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2557');d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2559-repeat');d.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
def open5(path):return ts.open(dict(driver='n5',kvstore=dict(driver='file',path=str(path)+'/'))).result()
for codec in ('raw','gzip'):
 source=src/f'{codec}-0';path=d/f'{codec}-trimmed';shutil.copytree(source,path);a=open5(path).read().result();meta=json.loads((path/'attributes.json').read_text());sh=meta['dimensions'];ch=meta['blockSize'];pos=tuple((n-1)//c for n,c in zip(sh,ch));f=path.joinpath(*map(str,pos));z=f.read_bytes();mode,rank=struct.unpack_from('>HH',z);oldshape=struct.unpack_from('>'+'I'*rank,z,4);end=4+4*rank;raw=gzip.decompress(z[end:])if codec=='gzip' else z[end:];v=np.frombuffer(raw,dtype='>i2').reshape(oldshape,order='F');clip=tuple(n-p*c for n,p,c in zip(sh,pos,ch));v=np.array(v[tuple(slice(0,c)for c in clip)],order='F')
 payload=v.tobytes(order='F');q=gzip.compress(payload,compresslevel=3,mtime=0)if codec=='gzip' else payload;f.write_bytes(struct.pack('>HH'+'I'*rank,mode,rank,*clip)+q)
 restored=open5(path).read().result();assert np.array_equal(a,restored)
 files={x.relative_to(path).as_posix():dict(sha=sha(x.read_bytes()),bytes=x.stat().st_size) for x in sorted(path.rglob('*'))if x.is_file()}
 queries=[]
 for name,sel in [('full',tuple(slice(0,n)for n in sh)),('edge',tuple(slice(n-c,n)for n,c in zip(sh,clip))),('point',tuple(slice(n-1,n)for n in sh))]:
  q=restored[sel];queries.append(dict(kind=name,region=','.join(f'{x.start}:{x.stop}:1'for x in sel),sha=sha(np.ascontiguousarray(q).tobytes()),shape=list(q.shape)))
 rows.append(dict(name=codec+'-trimmed',stage=0,path=str(path),files=files,queries=queries,logicalSHA=sha(a.tobytes()),shape=sh,dtype=str(a.dtype)))
 print(codec,'external accepted exact partial edge',oldshape,'->',clip,'bytes',len(z),'->',f.stat().st_size)
# Native external resizing semantics: actual populated source shrink then grow,
# track deleted block files and overlapping boundary old values.
path=d/'resize';shutil.copytree(src/'sparse-zstd-1',path);a=open5(path);before=a.read().result()
try:
 oldfiles={f.relative_to(path).as_posix() for f in path.rglob('*') if f.is_file()}
 a=a.resize(exclusive_max=[49,18,44]).result();shrunk=a.read().result();assert np.array_equal(shrunk,before[:49,:18,:44]);after={f.relative_to(path).as_posix()for f in path.rglob('*')if f.is_file()}
 a=a.resize(exclusive_max=list(before.shape)).result();grown=a.read().result()
 mask=np.ones(before.shape,dtype=bool);mask[:49,:18,:44]=False
 revived=int(np.count_nonzero(grown[mask]));original=int(np.count_nonzero(before[mask]));print('external resize',shrunk.shape,'deleted files',len(oldfiles-after),'regrown previously nonzero',revived,'of',original,'exact preserved inner',np.array_equal(grown[:49,:18,:44],shrunk))
 assert np.array_equal(grown[:49,:18,:44],shrunk)
except Exception as e:print('external resize not supported',type(e).__name__,str(e)[:200])
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
for metadata_only in (False,True):
 path=d/f'full-resize-{metadata_only}';shutil.copytree(src/'raw-0',path);a=open5(path);before=a.read().result();oldfiles={f.relative_to(path).as_posix():sha(f.read_bytes())for f in path.rglob('*')if f.is_file()}
 a=a.resize(exclusive_max=[49,18,44],resize_metadata_only=metadata_only).result();shrunk=a.read().result();after={f.relative_to(path).as_posix():sha(f.read_bytes())for f in path.rglob('*')if f.is_file()}
 a=a.resize(exclusive_max=list(before.shape)).result();grown=a.read().result();mask=np.ones(before.shape,dtype=bool);mask[:49,:18,:44]=False
 equal=int(np.count_nonzero((grown==before)&mask));revived=int(np.count_nonzero(grown[mask]));original=int(np.count_nonzero(before[mask]))
 assert np.array_equal(shrunk,before[:49,:18,:44]) and np.array_equal(grown[:49,:18,:44],shrunk)
 print('full resize metadata_only',metadata_only,'removed files',len(set(oldfiles)-set(after)),'changed retained',sum(oldfiles[k]!=v for k,v in after.items()),'outside nonzero restored',revived,'of',original,'outside exact original',equal,'of',np.count_nonzero(mask))
