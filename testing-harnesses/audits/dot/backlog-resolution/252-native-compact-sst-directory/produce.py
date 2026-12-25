from pathlib import Path
from rocksdict import Options,BlockBasedOptions,DBCompressionType,ChecksumType,SstFileWriter,Rdict
import sys,hashlib,tempfile
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
paths=sorted((root/'wholetrace47/corpus').glob('*.go.txt'))
rows=[]
for p in paths:
    b=p.read_bytes()
    rows.extend(b[i:i+512] for i in range(0,len(b),512))
    print('source',p.name,hashlib.sha256(b).hexdigest())
for name,codec,block in [('snappy-source4k','snappy',4096),('none-source8k','none',8192)]:
    opt=Options(raw_mode=True);opt.create_if_missing(True);opt.set_compression_type(getattr(DBCompressionType,codec)())
    tab=BlockBasedOptions();tab.set_block_size(block);tab.set_format_version(2);tab.set_block_restart_interval(16);tab.set_checksum_type(ChecksumType.crc32c());opt.set_block_based_table_factory(tab)
    f=out/(name+'.sst');w=SstFileWriter(opt);w.open(str(f))
    for i,v in enumerate(rows):w[i.to_bytes(8,'big')]=v
    w.finish()
    with tempfile.TemporaryDirectory() as d:
        db=Rdict(d,opt);db.ingest_external_file([str(f)])
        assert all(db[i.to_bytes(8,'big')]==v for i,v in enumerate(rows))
        db.close()
    print(name,codec,block,len(rows),f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest())
