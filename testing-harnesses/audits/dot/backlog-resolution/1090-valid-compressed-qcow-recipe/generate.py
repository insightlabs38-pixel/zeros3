import hashlib,json,math,pathlib,struct,sys,zlib,pyqcow
source=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);raw=(source/'ext2.raw').read_bytes();orig=(source/'ext2.qcow2').read_bytes()
assert hashlib.sha256(raw).hexdigest()=='a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80'
assert hashlib.sha256(orig).hexdigest()=='130bb8d85ee04deb9cffa1d731ee7348ddb045eaf3762f2141a5ddf9b7f4ecb8'
c=65536;l2=262144;x=62-(16-8); clusters=[(0,327680),(2,393216),(8,458752)]
out.mkdir(exist_ok=True);records=[]
for level,strategy in [(1,zlib.Z_DEFAULT_STRATEGY),(6,zlib.Z_DEFAULT_STRATEGY),(9,zlib.Z_DEFAULT_STRATEGY),(6,zlib.Z_FIXED)]:
 name=f'zlib-{level}-{strategy}';b=bytearray(orig);desc=[]
 for i,host in clusters:
  plain=raw[i*c:(i+1)*c];comp=zlib.compressobj(level,zlib.DEFLATED,-12,8,strategy);p=comp.compress(plain)+comp.flush()
  sectors=math.ceil(len(p)/512);assert 0<sectors<=c//512 and zlib.decompress(p,-12)==plain
  # Healthy test fixture retains preexisting aligned allocated host cluster,
  # changes only compressed descriptor and replaces its defined data/padding.
  struct.pack_into('>Q',b,l2+i*8,(1<<62)|((sectors-1)<<x)|host)
  b[host:host+c]=p+b'\0'*(c-len(p))
  fn=f'{name}-{i}.deflate';(out/fn).write_bytes(p)
  desc.append({'guest':i*c,'host':host,'stream':fn,'stream_bytes':len(p),'sectors':sectors,'stream_sha':hashlib.sha256(p).hexdigest(),'plain_sha':hashlib.sha256(plain).hexdigest()})
 fn=out/(name+'.qcow2');fn.write_bytes(b)
 q=pyqcow.file();q.open(str(fn),'r');assert q.media_size==len(raw) and q.get_backing_filename() in (None,'')
 actual=q.read_buffer(len(raw));q.close();assert actual==raw
 records.append({'name':name,'file':fn.name,'host_sha':hashlib.sha256(b).hexdigest(),'host_bytes':len(b),'cluster_bytes':c,'zlib_version':zlib.ZLIB_RUNTIME_VERSION,'library_oracle':pyqcow.get_version(),'clusters':desc})
print(json.dumps(records,indent=2))
