from pathlib import Path
from importlib.metadata import version
import hashlib
import struct
import rocksdict as r
assert version("rocksdict")=="0.3.28"
base=Path(__file__).resolve().parent/"data"
for name in ("dense_early","dense_delayed"):
    out=base/(name+".sst")
    if out.exists():out.unlink()
    o=r.Options(raw_mode=True)
    b=r.BlockBasedOptions();b.set_block_size(4096);b.set_format_version(5)
    o.set_block_based_table_factory(b);o.set_compression_type(r.DBCompressionType.snappy())
    w=r.SstFileWriter(o);w.open(str(out))
    for i in range(32768):
        k=b"record/"+struct.pack(">Q",i)
        width=700 if name=="dense_delayed" and i<512 else 32
        w[k]=hashlib.shake_256(k).digest(width)
    w.finish()
    assert w.file_size()==out.stat().st_size
    print(name,out.stat().st_size,hashlib.sha256(out.read_bytes()).hexdigest())
