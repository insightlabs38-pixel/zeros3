import pathlib,hashlib,json,struct,numpy as np,blosc2
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd-special2587')
sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for dt in ['<f4','<f8','>f4','>f8']:
 path=d/('scalar-'+dt.replace('<','le').replace('>','be'));a=blosc2.nans((),dtype=dt,storage=blosc2.Storage(urlpath=str(path),mode='w',contiguous=True));y=blosc2.open(str(path),mode='r');actual=np.asarray(y[...]);b=path.read_bytes();h=struct.unpack_from('>i',b,11)[0];data=struct.unpack_from('>q',b,39)[0];i=h+data;n=struct.unpack_from('<I',b,i+12)[0];off=list(struct.unpack('<Q',blosc2.decompress2(b[i:i+n])));assert off==[0x8200000000000000]
 can=np.asarray(actual,dtype=np.dtype(dt).newbyteorder('<'))
 rows.append(dict(name=path.name,stage=0,path=str(path),sparse=False,dtype=dt,shape=[],files={path.name:dict(sha=sha(b),bytes=len(b))},offsets=off,queries=[dict(region='',sha=sha(can.tobytes()),rawSHA=sha(actual.tobytes()),shape=[])],edgeRaw=actual.tobytes().hex()))
 print(dt,'scalar virtual raw',actual.tobytes().hex(),'canonical',can.tobytes().hex())
(p/'scalars.json').write_text(json.dumps(rows,indent=1)+'\n')
