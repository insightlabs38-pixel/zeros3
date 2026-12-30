import sys,pathlib,hashlib,zlib,gzip,struct,subprocess,json,tarfile,io
def sha(b):return hashlib.sha256(b).hexdigest()
def split(b):
 assert b[:3]==b'\x1f\x8b\x08' and b[3]&224==0
 flags=b[3];p=10
 if flags&4:
  n=struct.unpack_from('<H',b,p)[0];p+=2+n
 for mask in (8,16):
  if flags&mask:p=b.index(0,p)+1
 if flags&2:p+=2
 payload=b[p:-8];z=zlib.decompressobj(-15);v=z.decompress(payload)+z.flush();assert z.eof and not z.unused_data and not z.unconsumed_tail
 assert gzip.decompress(b)==v and struct.unpack('<II',b[-8:])==(zlib.crc32(v),len(v)&0xffffffff)
 return b[:p],payload,b[-8:],v
def result(root,goexe):
 rows=[]
 for p in sorted(root.glob('*.gz')):
  b=p.read_bytes();h,d,t,v=split(b);attempts=[]
  def examine(name,l,data):
   assert zlib.decompress(data,-15)==v
   exact=data==d
   if exact:assert sha(h+data+t)==sha(b)
   attempts.append({'implementation':name,'level':l,'bytes':len(data),'sha':sha(data),'exact':exact})
  for l in range(1,10):
   z=zlib.compressobj(l,zlib.DEFLATED,-15);examine('python-zlib-'+zlib.ZLIB_RUNTIME_VERSION,l,z.compress(v)+z.flush())
  for l in (1,6,9):
   q=subprocess.run(['gzip','-n',f'-{l}','-c'],input=v,capture_output=True,check=True).stdout
   qh,qd,qt,qv=split(q);assert qv==v;examine('gnu-gzip',l,qd)
  q=json.loads(subprocess.run([goexe],input=v,capture_output=True,check=True).stdout)
  for r in q['Rows']:attempts.append({'implementation':q['Go'],'level':r['Level'],'bytes':r['Bytes'],'sha':r['SHA'],'exact':r['SHA']==sha(d)})
  members=[]
  if '.tar.' in p.name:
   with tarfile.open(fileobj=io.BytesIO(v),mode='r:')as tar:
    for m in tar:
     if m.isfile():
      q=tar.extractfile(m).read();members.append({'name':pathlib.Path(m.name).name,'size':len(q),'sha':sha(q)})
    members.sort(key=lambda x:x['name'])
  rows.append({'name':p.name,'wireBytes':len(b),'wireSHA':sha(b),'headerBytes':len(h),'trailerBytes':len(t),'deflateBytes':len(d),'deflateSHA':sha(d),'decodedBytes':len(v),'decodedSHA':sha(v),'attempts':attempts,'memberInventory':members})
 return {'gzip':subprocess.check_output(['gzip','--version'],text=True).splitlines()[0],'zlib':zlib.ZLIB_RUNTIME_VERSION,'results':rows}
if __name__=='__main__':print(json.dumps(result(pathlib.Path(sys.argv[1]),sys.argv[2]),sort_keys=True,separators=(',',':')))
