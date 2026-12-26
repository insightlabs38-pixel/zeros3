import pathlib,sys,hashlib,json
from rocksdict import Options,BlockBasedOptions,DBCompressionType,ChecksumType,SstFileWriter
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True);src=pathlib.Path(sys.argv[2]).read_bytes();out=[]
for name,codec,block,n,step in [('zstd-4k','zstd',4096,256,389),('zstd-16k','zstd',16384,512,1601),('zstd-32k','zstd',32768,1024,2003),('snappy-8k','snappy',8192,256,761),('raw-8k','none',8192,256,761)]:
 o=Options(raw_mode=True);o.set_compression_type(getattr(DBCompressionType,codec)())
 b=BlockBasedOptions();b.set_format_version(5);b.set_block_size(block);b.set_block_restart_interval(16);b.set_checksum_type(ChecksumType.crc32c());o.set_block_based_table_factory(b)
 path=d/(name+'.sst');w=SstFileWriter(o);w.open(str(path))
 for i in range(n):
  at=(i*step+100000)%(len(src)-384);w[f'row/{i:08d}'.encode()]=src[at:at+384]
 w.finish();blob=path.read_bytes();out.append(dict(name=name,codec=codec,block=block,rows=n,step=step,bytes=len(blob),sha256=hashlib.sha256(blob).hexdigest(),source_sha256=hashlib.sha256(src).hexdigest()))
 print(out[-1],flush=True)
(d/'manifest.json').write_text(json.dumps(out,indent=2)+'\n')
