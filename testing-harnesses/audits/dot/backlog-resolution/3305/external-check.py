import pathlib,sys,struct,hashlib,json,zlib,pyarrow as pa,pyarrow.parquet as pq
# Reuse the previous independently tested Compact Thrift reader/serializer.
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('def project(')])
root=pathlib.Path('studies/3305');source=root/'file_reference.parquet';b=source.read_bytes();assert sha(b)=='135eb2c90319a4c01798c7b8f8e381a696f6ba5333e78a1ed0d379351a0de243'
def physical(path):
 b=path.read_bytes();n=struct.unpack_from('<I',b,len(b)-8)[0];off=len(b)-8-n;r=Reader(b,off);f=r.st();assert r.at==len(b)-8
 groups=[x for x in val(f,2)[1] if 10 in x and 19 in val(x,10)]
 for x in groups:assert val(x,4)==b'file' and val(x,10)=={19:(12,{})};del x[10]
 raw=st(f);copy=b[:off]+raw+struct.pack('<I',len(raw))+b'PAR1';assert copy[:off]==b[:off]
 return pq.ParquetFile(pa.BufferReader(copy)).read(),len(groups),off
fields=('uri','offset','size','content_type','checksum','inline')
hello=b'hello';sh='SHA-256:'+hashlib.sha256(hello).hexdigest()
def d(**x):return {k:x.get(k)for k in fields}
expected=[d(content_type='image/png',inline=bytes.fromhex('89504e470d0a1a0a')),d(content_type='text/plain',inline=b''),d(uri='s3://bucket/images/cat.jpg',content_type='image/jpeg'),d(uri='https://example.com/archive.tar',size=1024),d(uri='s3://bucket/archive.tar',offset=4096,size=51200,content_type='image/png'),d(uri='s3://bucket/archive.tar',offset=0,size=0),d(uri='s3://bucket/greeting.txt',offset=0,size=5,content_type='text/plain',checksum=sh,inline=hello),d(uri='images/cat.jpg',content_type='image/jpeg'),d(checksum='MD5:'+hashlib.md5(hello).hexdigest(),inline=hello),d(checksum='CRC32:'+format(zlib.crc32(hello),'08x'),inline=hello),d(checksum='CRC32C:9a71bb4c',inline=hello),d(checksum=sh,inline=hello),d(uri='s3://bucket/images/cat.jpg',checksum='ETAG:"9b2cf535f27731c974343645a3985328"'),None,d(checksum='UNKNOWN:0123456789abcdef',inline=hello)]
def norm(v):
 if v is None:return None
 return {k:(x.hex() if isinstance(x,bytes) else x) for k,x in v.items()}
def crc32c(x):
 v=0xffffffff
 for q in x:
  v^=q
  for _ in range(8):v=(v>>1)^(0x82f63b78 if v&1 else 0)
 return format(v^0xffffffff,'08x')
assert crc32c(hello)=='9a71bb4c'
t,n,off=physical(source);assert n==1 and t['id'].to_pylist()==list(range(15)) and t['file'].to_pylist()==expected
try:pq.ParquetFile(source);direct='supported'
except Exception as e:direct=type(e).__name__+': '+str(e)
rows=[{'id':i,'file':norm(x)}for i,x in enumerate(expected)];(root/'expected.json').write_text(json.dumps(rows,sort_keys=True,separators=(',',':'))+'\n')
out={'source_sha':sha(b),'source_bytes':len(b),'producer':'Hardwood official parquet-testing','pyarrow':pa.__version__,'direct_read':direct,'compat_footer_only':True,'unchanged_prefix_bytes':off,'rows':rows,'local_checksum_algorithms':['SHA-256','MD5','CRC32','CRC32C'],'unverified':['ETAG','UNKNOWN'],'external_reads':0}
if len(sys.argv)>1:
 dest=pathlib.Path(sys.argv[1]);out['projections']=[]
 for name,k in [('full',('id','file')),('file',('file',)),('id',('id',))]:
  p=dest/(name+'.parquet');u,a,l=physical(p);assert a==int('file'in k)and u.column_names==list(k)
  for col in k:assert u[col].to_pylist()==t[col].to_pylist()
  out['projections'].append(dict(name=name,rows=u.num_rows,annotation=a,bytes=p.stat().st_size,sha=sha(p.read_bytes())))
print(json.dumps(out,indent=2,sort_keys=True))
