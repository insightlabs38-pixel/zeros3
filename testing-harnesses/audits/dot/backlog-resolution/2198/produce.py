import pathlib,hashlib,json
import numpy as np,zarr
d=pathlib.Path(__file__).parent
g=zarr.open_group(str(d/'data'),mode='w')
sources=[('go','/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go',4<<20),('compile','/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile',8<<20),('engine','/tmp/zs-base223/zeros3.go',1<<20)]
manifest={}
for name,p,shard in sources:
 x=np.memmap(p,dtype='u1',mode='r')
 a=g.create_array(name,data=x,chunks=(65536,),shards={'shape':(shard,),'index_location':'start' if name=='compile' else 'end'},compressors=[zarr.codecs.ZstdCodec(level=3)],serializer=zarr.codecs.BytesCodec(),fill_value=0)
 h=hashlib.sha256(x).hexdigest();assert hashlib.sha256(np.asarray(a[:]).tobytes()).hexdigest()==h;manifest[name]={'logical':int(x.size),'sha256':h}
w=np.asarray(zarr.open_array('/tmp/zs-resume/studies/2146/plain',mode='r')[:])
a=g.create_array('weather',data=w,chunks=(17,5,13),compressors=[zarr.codecs.ZstdCodec(level=1)],serializer=zarr.codecs.BytesCodec(endian='little'),fill_value=0)
h=hashlib.sha256(w.tobytes()).hexdigest();assert hashlib.sha256(np.asarray(a[:]).tobytes()).hexdigest()==h;manifest['weather']={'logical':w.nbytes,'sha256':h}
files={str(p.relative_to(d/'data')):{'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()}for p in (d/'data').rglob('*')if p.is_file()}
(d/'fixture.json').write_text(json.dumps({'arrays':manifest,'files':files},indent=1)+'\n')
print('actual arrays',manifest,'files',len(files),'physical',sum(v['bytes'] for v in files.values()))
