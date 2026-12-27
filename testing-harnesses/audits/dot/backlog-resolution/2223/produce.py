from pathlib import Path
import hashlib,json
import numpy as np,zarr
d=Path(__file__).parent
src=Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile')
x=np.memmap(src,dtype='u1',mode='r')
root=zarr.open_group(str(d/'data'),mode='w')
# One real 28 MB shard, uncompressed inner chunks; actual external producer
# writes the data and index. The ordinary large-file case is covered by the
# exact standalone ELF reader comparison.
a=root.create_array('large',data=x,chunks=(65536,),shards={'shape':(int((x.size+65535)//65536)*65536,),'index_location':'start'},compressors=[],serializer=zarr.codecs.BytesCodec(),fill_value=0)
assert hashlib.sha256(np.asarray(a[:]).tobytes()).hexdigest()==hashlib.sha256(x).hexdigest()
files={str(p.relative_to(d/'data')):{'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()} for p in (d/'data').rglob('*') if p.is_file()}
(d/'fixture.json').write_text(json.dumps({'logical':int(x.size),'sha256':hashlib.sha256(x).hexdigest(),'files':files},indent=1)+'\n')
print(zarr.__version__,json.dumps(files),hashlib.sha256(x).hexdigest())
