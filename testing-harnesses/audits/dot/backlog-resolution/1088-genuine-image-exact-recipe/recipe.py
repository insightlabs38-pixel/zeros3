import base64,hashlib,json,pathlib,struct,sys,zlib
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(__file__).parent
pins={n:(g,h) for n,g,h in (l.split('\t') for l in (out/'sources.tsv').read_text().splitlines()[1:])}
def file(n):
 b=(root/n).read_bytes();assert hashlib.sha256(b).hexdigest()==pins[n][1] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==pins[n][0];return b
raw=file('ext2.raw')
def get(b,off,n):
 assert 0<=off<=len(b) and 0<=n<=len(b)-off;return b[off:off+n]
def qcow(b):
 assert b[:4]==b'QFI\xfb'
 ver,back,backn,cb,size,encrypt,l1n,l1,ref,refn,sn,sno=struct.unpack('>IQIIQIIQQIIQ',get(b,4,68))
 incompat,compat,auto,reforder,hlen=struct.unpack('>QQQII',get(b,72,32))
 assert (ver,back,backn,cb,size,encrypt,l1n,refn,sn,sno,incompat,compat,auto,reforder,hlen)==(3,0,0,16,len(raw),0,1,1,0,0,0,0,0,4,112)
 c=1<<cb;assert l1%c==ref%c==0
 mask=0x00fffffffffffe00
 ptr=struct.unpack('>Q',get(b,l1,8))[0];assert ptr&~(mask|(1<<63))==0
 l2=ptr&mask;assert l2%c==0 and l2
 assert len(raw)%c==0
 # Healthy fixed sample has no compressed, explicit-zero, or external-data entries.
 refs=[];decoded=bytearray(len(raw))
 for i in range(len(raw)//c):
  x=struct.unpack('>Q',get(b,l2+i*8,8))[0]
  if x==0:continue
  assert x&~(mask|(1<<63))==0
  host=x&mask;assert host and host%c==0
  decoded[i*c:(i+1)*c]=get(b,host,c);refs.append((host,i*c,c))
 # Confirm actual reference-count metadata for this exact no-snapshot single-owner sample.
 refblock=struct.unpack('>Q',get(b,ref,8))[0];assert refblock%c==0
 for i in range(len(b)//c):assert struct.unpack('>H',get(b,refblock+i*2,2))[0]==1
 return bytes(decoded),refs,dict(cluster=c,l1=l1,l2=l2,ref_table=ref,ref_block=refblock)
def vmdk(b):
 magic,ver,flags,cap,grain,do,ds,ng,rgd,gd,over=struct.unpack_from('<IIIQQQQIQQQ',b)
 assert (magic,ver,flags,cap,grain,ng)==(0x564d444b,1,3,len(raw)//512,128,512)
 d=get(b,do*512,ds*512).split(b'\0',1)[0].decode('ascii')
 assert 'parentCID=ffffffff' in d and 'createType="monolithicSparse"' in d and 'RW 8192 SPARSE "ext2.vmdk"' in d and 'parentFileNameHint' not in d
 c=grain*512;assert len(raw)%c==0 and cap*512==len(raw)
 gtp=struct.unpack('<I',get(b,gd*512,4))[0];rgtp=struct.unpack('<I',get(b,rgd*512,4))[0]
 gt=get(b,gtp*512,ng*4);rgt=get(b,rgtp*512,ng*4);assert gt==rgt
 decoded=bytearray(len(raw));refs=[]
 for i in range(len(raw)//c):
  sector=struct.unpack_from('<I',gt,i*4)[0]
  if sector==0:continue
  host=sector*512;assert host>=over*512 and host%c==0
  decoded[i*c:(i+1)*c]=get(b,host,c);refs.append((host,i*c,c))
 return bytes(decoded),refs,dict(grain=c,primary_grain_table=gtp,redundant_grain_table=rgtp,descriptor_sectors=ds)
def recipe(name,decode):
 b=file(name);plain,refs,geometry=decode(b);assert plain==raw
 refs=sorted(refs);covered=0;meta=[]
 for h,p,n in refs:
  assert h>=covered and p+n<=len(raw)
  if h>covered:meta.append((covered,h-covered,base64.b64encode(zlib.compress(get(b,covered,h-covered),6)).decode()))
  covered=h+n
 if covered<len(b):meta.append((covered,len(b)-covered,base64.b64encode(zlib.compress(b[covered:],6)).decode()))
 r=dict(version=1,format=name,host_size=len(b),host_sha=hashlib.sha256(b).hexdigest(),raw_size=len(raw),raw_sha=hashlib.sha256(raw).hexdigest(),refs=refs,metadata=meta)
 wire=json.dumps(r,separators=(',',':')).encode()
 # Restore without any dependence on original file contents.
 x=json.loads(wire);restored=bytearray(x['host_size']);ranges=[]
 for h,p,n in x['refs']:restored[h:h+n]=get(raw,p,n);ranges.append((h,h+n))
 for h,n,p in x['metadata']:
  data=zlib.decompress(base64.b64decode(p));assert len(data)==n;restored[h:h+n]=data;ranges.append((h,h+n))
 at=0
 for lo,hi in sorted(ranges):assert lo==at;at=hi
 assert at==len(b) and hashlib.sha256(restored).hexdigest()==x['host_sha'] and bytes(restored)==b
 (out/(name+'.recipe.json')).write_bytes(wire)
 return dict(name=name,physical=len(b),logical=len(raw),references=len(refs),reference_bytes=sum(n for _,_,n in refs),opaque_bytes=sum(n for _,n,_ in meta),opaque_compressed=sum(len(base64.b64decode(p)) for _,_,p in meta),recipe_bytes=len(wire),geometry=geometry,raw_sha=x['raw_sha'],host_sha=x['host_sha'])
r=[recipe('ext2.qcow2',qcow),recipe('ext2.vmdk',vmdk)]
(out/'results.json').write_text(json.dumps(r,indent=2));print(json.dumps(r,indent=2))
