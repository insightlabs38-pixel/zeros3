import ctypes as C,pathlib,sys,os,hashlib,subprocess,json,struct,zlib,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-android-sparse3535';libdir=d/'root/usr/lib/x86_64-linux-gnu/android'
for lib in ('liblog.so.0','libbase.so.0'):C.CDLL(str(libdir/lib),mode=C.RTLD_GLOBAL)
l=C.CDLL(str(libdir/'libsparse.so.0'));l.sparse_file_import.argtypes=[C.c_int,C.c_bool,C.c_bool];l.sparse_file_import.restype=C.c_void_p;l.sparse_file_destroy.argtypes=[C.c_void_p]
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
output=d/'writer3582';output.mkdir(exist_ok=True)
def produce(src,block,dst,crcflag):
 n=src.stat().st_size;assert n%block==0 and n//block<=0xffffffff
 runs=[];crc=0;whole=hashlib.sha256()
 with src.open('rb')as f:
  for i in range(n//block):
   b=f.read(block);assert len(b)==block;crc=zlib.crc32(b,crc);whole.update(b)
   pat=b[:4];kind=0xcac3 if not any(b)else 0xcac2 if b==pat*(block//4)else 0xcac1
   if kind!=0xcac2:pat=b''
   if runs and (runs[-1][0],runs[-1][1])==(kind,pat) and (kind!=0xcac1 or (runs[-1][3]+1)*block+12<=0xffffffff):
    runs[-1][3]+=1
   else:runs.append([kind,pat,i,1])
 with dst.open('wb')as w,src.open('rb')as f:
  w.write(struct.pack('<I4H4I',0xed26ff3a,1,0,28,12,block,n//block,len(runs)+int(crcflag),0))
  for kind,pat,i,count in runs:
   body=count*block if kind==0xcac1 else len(pat);w.write(struct.pack('<2H2I',kind,0,count,12+body))
   if kind==0xcac1:
    f.seek(i*block);remain=body
    while remain:
     q=f.read(min(remain,1<<20));assert q;w.write(q);remain-=len(q)
   elif kind==0xcac2:w.write(pat)
  if crcflag:w.write(struct.pack('<2H2II',0xcac4,0,0,16,crc))
 return dict(wire=dst.stat().st_size,wire_sha=sha(dst),raw_sha=whole.hexdigest(),crc=crc,crc_included=crcflag,runs=len(runs),raw=sum(c*block for k,_,_,c in runs if k==0xcac1),fill=sum(c*block for k,_,_,c in runs if k==0xcac2),zero=sum(c*block for k,_,_,c in runs if k==0xcac3))
rows=[]
for r in json.load(open(pathlib.Path(__file__).parent.parent/'3535/out/result.json')):
 src=pathlib.Path(r['source']);a=output/(r['name']+'-a.simg');b=output/(r['name']+'-b.simg');x=produce(src,r['block'],a,r['crc']);y=produce(src,r['block'],b,r['crc']);assert x==y and x['raw_sha']==r['raw_sha']
 with a.open('rb')as f:
  h=l.sparse_file_import(f.fileno(),True,True);assert h;l.sparse_file_destroy(h)
 with tempfile.TemporaryDirectory(dir=output)as td:
  out=pathlib.Path(td)/'expanded';subprocess.run([str(d/'root/usr/bin/simg2img'),str(a),str(out)],env=dict(os.environ,LD_LIBRARY_PATH=str(libdir)),check=True);assert sha(out)==r['raw_sha']
 rows.append(dict(name=r['name'],source=r['source'],block=r['block'],logical=r['logical'],external_wire=r['wire'],**x))
print(json.dumps(rows,indent=2))
