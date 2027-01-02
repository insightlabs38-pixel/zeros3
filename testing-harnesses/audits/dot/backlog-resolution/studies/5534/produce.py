from pathlib import Path
from rocksdict import Options,BlockBasedOptions,DBCompressionType,ChecksumType,SstFileWriter,Rdict
import sys,hashlib,tempfile,gzip,json
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
src=root/'owner263/zeros3.go';events=root/'fixtures/pypi4979/events.jsonl.gz'
source=src.read_bytes();assert hashlib.sha256(source).hexdigest()=='11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e'
raw=gzip.decompress(events.read_bytes()).splitlines();assert len(raw)==21559
print('source',hashlib.sha256(source).hexdigest(),'events',hashlib.sha256(events.read_bytes()).hexdigest())
panels=[('source-snappy4k','snappy',4096,[source[i:i+512]for i in range(0,len(source),512)]),('events-none4k','none',4096,raw),('events-zstd8k','zstd',8192,raw),('tiny-none','none',4096,raw[:19])]
for name,codec,block,rows in panels:
 opt=Options(raw_mode=True);opt.create_if_missing(True);opt.set_compression_type(getattr(DBCompressionType,codec)())
 tab=BlockBasedOptions();tab.set_block_size(block);tab.set_format_version(2);tab.set_block_restart_interval(16);tab.set_checksum_type(ChecksumType.crc32c());opt.set_block_based_table_factory(tab)
 f=out/(name+'.sst');w=SstFileWriter(opt);w.open(str(f))
 for i,v in enumerate(rows):w[i.to_bytes(8,'big')]=v
 w.finish()
 with tempfile.TemporaryDirectory() as d:
  db=Rdict(d,opt);db.ingest_external_file([str(f)]);assert all(db[i.to_bytes(8,'big')]==v for i,v in enumerate(rows));db.close()
 print(name,codec,block,len(rows),f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest(),flush=True)
