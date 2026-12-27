import pathlib,hashlib,json
from rocksdict import Options,BlockBasedOptions,DBCompressionType,ChecksumType,SstFileWriter
d=pathlib.Path(__file__).parent/'data';srcs=pathlib.Path('/tmp/zs-resume/studies/1980/data');rows=[]
for name,src,n,step,codec in [('major-snappy','actual-major-old-2.2-16384-rev0.lance',32768,761,'snappy'),('near-raw','actual-near-old-2.2-16384-rev0.lance',65536,389,'none')]:
 body=(srcs/src).read_bytes();o=Options(raw_mode=True);o.set_compression_type(getattr(DBCompressionType,codec)());b=BlockBasedOptions();b.set_format_version(5);b.set_block_size(1024);b.set_block_restart_interval(16);b.set_checksum_type(ChecksumType.crc32c());o.set_block_based_table_factory(b);p=d/(name+'.sst');w=SstFileWriter(o);w.open(str(p))
 for i in range(n):
  at=(i*step+7000)%(len(body)-128);w[f'row/{i:08d}'.encode()]=body[at:at+128]
 w.finish();v=p.read_bytes();rows.append(dict(name=name,source=src,source_sha=hashlib.sha256(body).hexdigest(),rows=n,bytes=len(v),sha256=hashlib.sha256(v).hexdigest(),codec=codec));print(rows[-1],flush=True)
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
