import pathlib,json,hashlib
import zarr,numpy as np
d=pathlib.Path(__file__).parent;raw=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/t5-zstd-base',mode='r')[:]).ravel()[:128*16*8].reshape(128,16,8).copy();out=[]
for name,sep,codec in [('start-dot-zstd','.',[zarr.codecs.BytesCodec(endian='little'),zarr.codecs.ZstdCodec(level=3)]),('start-slash-raw','/',[zarr.codecs.BytesCodec(endian='little')])]:
 x=raw.copy();x[16:32,4:8,0:4]=0;p=d/'data'/name
 zarr.create_array(store=str(p),data=x,chunks=(32,8,8),compressors=[],serializer=zarr.codecs.ShardingCodec(chunk_shape=(16,4,4),codecs=codec,index_location='start',subchunk_write_order='morton'),chunk_key_encoding={'name':'default','configuration':{'separator':sep}},fill_value=0.0,overwrite=True)
 v=np.asarray(zarr.open_array(str(p),mode='r')[:]);assert v.tobytes()==x.tobytes();m=json.loads((p/'zarr.json').read_text());assert m['codecs'][0]['configuration']['index_location']=='start'
 out.append(dict(name=name,shape=list(v.shape),logical_sha256=hashlib.sha256(v.tobytes()).hexdigest(),files=[dict(path=str(q.relative_to(p)),bytes=q.stat().st_size,sha256=hashlib.sha256(q.read_bytes()).hexdigest())for q in sorted(p.rglob('*'))if q.is_file()]));print(name,len(out[-1]['files']),out[-1]['logical_sha256'],flush=True)
(d/'manifest.json').write_text(json.dumps(out,indent=2)+'\n')
