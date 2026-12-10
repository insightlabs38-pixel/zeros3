from pathlib import Path
from importlib.metadata import version
import hashlib
import struct
import rocksdict as r

assert version("rocksdict")=="0.3.28"
dest=Path(__file__).resolve().parent/"data"
for name,codec in (("wide_plain",r.DBCompressionType.none()),("wide_snappy",r.DBCompressionType.snappy())):
    out=dest/(name+".sst")
    if out.exists():out.unlink()
    opts=r.Options(raw_mode=True)
    bb=r.BlockBasedOptions()
    bb.set_block_size(1024)
    bb.set_format_version(5)
    opts.set_block_based_table_factory(bb)
    opts.set_compression_type(codec)
    w=r.SstFileWriter(opts)
    w.open(str(out))
    n=65536
    for i in range(n):
        key=f"tenant/{i//256:05d}/row/{i:08d}".encode()
        payload=(f"stream/{i//256:05d}/category/{(i//13)%97:03d}/".encode()*3)+hashlib.shake_256(struct.pack("<Q",i)).digest(22)
        w[key]=payload
    w.finish()
    assert w.file_size()==out.stat().st_size
    print(name,"RocksDict",version("rocksdict"),"records",n,"block_size",1024,"format",5,out.stat().st_size,hashlib.sha256(out.read_bytes()).hexdigest())
