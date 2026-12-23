from pathlib import Path
from rocksdict import Options,BlockBasedOptions,DBCompressionType,ChecksumType,SstFileWriter,Rdict
import sys,hashlib,tempfile
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
def options(codec,block):
    opt=Options(raw_mode=True);opt.create_if_missing(True)
    opt.set_compression_type(getattr(DBCompressionType,codec)())
    tab=BlockBasedOptions();tab.set_block_size(block);tab.set_format_version(2);tab.set_block_restart_interval(16);tab.set_checksum_type(ChecksumType.crc32c())
    opt.set_block_based_table_factory(tab);return opt
def create(name,codec,block,rows):
    opt=options(codec,block);f=out/(name+'.sst')
    w=SstFileWriter(opt);w.open(str(f))
    for i,v in enumerate(rows):w[i.to_bytes(8,'big')]=v
    w.finish()
    h=hashlib.sha256(f.read_bytes()).hexdigest()
    with tempfile.TemporaryDirectory() as d:
        db=Rdict(d,opt);db.ingest_external_file([str(f)])
        assert all(db[i.to_bytes(8,'big')]==v for i,v in enumerate(rows))
        db.close()
    assert hashlib.sha256(f.read_bytes()).hexdigest()==h
    print(name,codec,block,'rows',len(rows),'logical',sum(len(v) for v in rows),'sst',f.stat().st_size,'sha256',h)
logs=[]
for p in [root/'f49-measure/data/HDFS_2k.log',root/'f49-measure/data/Apache_2k.log',root/'f49-measure/hold-data/Linux_2k.log']:
    logs.extend(p.read_bytes().splitlines())
src=(root/'wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt').read_bytes()
source=[src[i:i+512] for i in range(0,len(src),512)]
for n,c,b,rows in [('zstd-small','zstd',4096,logs[:256]),('zstd-logs4k','zstd',4096,logs),('zstd-source4k','zstd',4096,source),('zstd-source16k','zstd',16384,source),('snappy-logs','snappy',4096,logs),('none-logs','none',4096,logs)]:
    create(n,c,b,rows)
for p in [root/'f49-measure/data/HDFS_2k.log',root/'f49-measure/data/Apache_2k.log',root/'f49-measure/hold-data/Linux_2k.log',root/'wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt']:
    print('source',p,hashlib.sha256(p.read_bytes()).hexdigest())
