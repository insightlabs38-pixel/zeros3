import pathlib,sys,os,struct,json,hashlib,bisect,subprocess,re
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0,str(root/'3394'));from hashes import hashname
# Reuse explicitly verified independent filesystem reader definitions only.
src=(root/'3391/inspect.py').read_text().split('base=pathlib.Path(sys.argv[1]);')[0]
exec(compile(src,'extfs_reference','exec'))
tools=base/'zs-extfs3383/root';env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu')
def oracle(p,path):
 o=subprocess.check_output([str(tools/'usr/sbin/debugfs'),'-R',f'ls -p {path}',str(p)],env=env,stderr=subprocess.DEVNULL).decode()
 return {x.split('/')[5]:int(x.split('/')[1])for x in o.splitlines()if x.startswith('/') and x.split('/')[5]not in ('','.','..') and int(x.split('/')[1])!=0}
def routes(p,n,path,queries):
 x=Image(p);r=x.inode(n);assert r['flags']&0x1000
 seed=struct.unpack_from('<4I',x.sb,0xec);mapping={}
 for k,phys,count,uw in x.mappings(r):
  assert not uw
  for i in range(count):mapping[k+i]=phys+i
 assert len(mapping)*x.bs==r['size']
 def block(k):return x.data_block(mapping[k])
 hroot=block(0);ver=hroot[28]+(3 if hroot[28]<=2 and U32(x.sb,0x160)&2 else 0);depth=hroot[30]
 assert ver in range(6) and depth<=2 and U32(hroot,0)==n and hroot[8:9]==b'.' and hroot[20:22]==b'..'
 seen={0};leaves=[];names={}
 def index(b,off,lo,hi):
  limit,count=struct.unpack_from('<HH',b,off);tail=off+limit*8;assert 1<=count<=limit and tail+8==x.bs
  assert crc(crc(r['seed'],b[:off+count*8]),b[tail:tail+4]+bytes(4))==U32(b,tail+4)
  h=[lo]+[U32(b,off+i*8)for i in range(1,count)]+[hi];assert all(a<=b for a,b in zip(h,h[1:]))
  return [(h[i],h[i+1],U32(b,off+i*8+4))for i in range(count)]
 def leaf(b):
  end=len(b)-12;assert struct.unpack_from('<IHBB',b,end)==(0,12,0,0xde) and crc(r['seed'],b[:end])==U32(b,end+8)
  out={};at=0
  while at<end:
   ino,rec,l=U32(b,at),U16(b,at+4),b[at+6];assert rec>=8 and rec%4==0 and at+rec<=end and l<=rec-8
   if ino:
    name=b[at+8:at+8+l].decode();assert name not in out;out[name]=ino
   at+=rec
  return out
 def walk(b,off,depth,lo,hi):
  for lower,upper,k in index(b,off,lo,hi):
   assert k not in seen;seen.add(k);z=block(k)
   if depth:assert U32(z,0)==0 and U16(z,4)==x.bs;walk(z,8,depth-1,lower,upper)
   else:
    leaves.append((lower,k))
    for name,ino in leaf(z).items():
     major,_=hashname(name.encode(),ver,seed);assert lower&~1<=major<upper and name not in names
     x.inode(ino);names[name]=ino
 walk(hroot,32,depth,0,1<<32);assert seen==set(mapping)
 expected=oracle(p,path);assert names==expected
 proof=x.read_bytes;proofcalls=x.calls
 lows=[lo for lo,_ in leaves];receipts=[]
 for name in queries:
  major,_=hashname(name.encode(),ver,seed);i=bisect.bisect_right(lows,major)-1;assert i>=0
  selected=[leaves[i][1]];j=i+1
  while j<len(leaves) and lows[j]&1 and lows[j]&~1==major:selected.append(leaves[j][1]);j+=1
  before=x.read_bytes;got=[]
  for k in selected:
   found=leaf(block(k)).get(name)
   if found is not None:x.inode(found);got.append(found)
  assert got==([expected[name]]if name in expected else [])
  receipts.append(dict(name_length=len(name.encode()),present=name in expected,blocks=len(selected),read_bytes=x.read_bytes-before))
 return dict(image=p.name,path=path,depth=depth,leaves=len(leaves),names=len(names),verified_bytes=proof,verified_calls=proofcalls,queries=receipts)
m=json.load(open(root/'3390/out/result.json'))['receipt'];c=json.load(open(root/'3396/out/result.json'))
small=base/'zs-extfs3390/extent-htree.img';coll=base/'zs-ext-collision3396/collision.img'
cdir=oracle(coll,'/')['d15']
out=[routes(small,m['directory_inode'],'/bigdir',['entry-000000.dat','entry-000768.dat','entry-001535.dat','missing']+[f'entry-{i:06d}.dat'for i in range(0,1536,101)]),routes(coll,cdir,'/d15',c['pair']+['x'*200,'missing'])]
large=root/'3400/out/result.json'
if large.is_file() and large.stat().st_size:
 z=json.load(open(large))['receipt'];out.append(routes(base/'zs-ext-htree3400/large-index.img',z['directory_inode'],'/bigdir',['long-entry-'+'x'*181+f'{i:08x}'for i in (0,100,4500,8999)]+['missing']))
print(json.dumps(dict(receipts=out),indent=2))
