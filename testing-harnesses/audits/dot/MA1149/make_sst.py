from pathlib import Path
import hashlib
from importlib.metadata import version
import random
import shutil
import tempfile
import rocksdict as r

assert version('rocksdict')=='0.3.28'
out=Path(__file__).resolve().parent/'inputs'
for tag,codec,seed in (('plain',r.DBCompressionType.none(),901),('snappy',r.DBCompressionType.snappy(),111)):
    with tempfile.TemporaryDirectory(dir=out) as scratch:
        data=Path(scratch)
        opts=r.Options(raw_mode=True)
        opts.create_if_missing(True)
        opts.set_compression_type(codec)
        opts.set_disable_auto_compactions(True)
        opts.set_write_buffer_size(64 << 20)
        bb=r.BlockBasedOptions()
        bb.set_block_size(1024)
        bb.set_format_version(5)
        opts.set_block_based_table_factory(bb)
        db=r.Rdict(str(data),opts)
        oldest=db.snapshot()
        order=list(range(32768))
        random.Random(seed).shuffle(order)
        for i in order:
            key=f'tenant/{i//256:05d}/row/{i:08d}'.encode()
            value=(f'db/{seed:03d}/tenant/{i//256:05d}/category/{i%97:02d}/'.encode()*4)+hashlib.sha256(str(i).encode()).digest()
            db[key]=value
        db.flush()
        files=sorted(data.glob('*.sst'))
        assert len(files)==1,files
        file=out/f'flush-{tag}.sst'
        shutil.copyfile(files[0],file)
        print(tag,32768,seed,file.stat().st_size,hashlib.sha256(file.read_bytes()).hexdigest())
        del oldest
        db.close()
