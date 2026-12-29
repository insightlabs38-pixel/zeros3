import pathlib,sys,os,json,struct,hashlib,tempfile,re,subprocess
root=pathlib.Path(__file__).resolve().parent.parent
exec(compile((root/'3386/inspect.py').read_text().split('base=pathlib.Path(sys.argv[1]);')[0],'extfs_reference','exec'))
base=pathlib.Path(sys.argv[1]);tools=base/'zs-extfs3383/root';env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu')
prefix={0:'',1:'user.',2:'system.posix_acl_access',3:'system.posix_acl_default',4:'trusted.',6:'security.',7:'system.',8:'system.richacl'}
def attributes(x,r):
 out={};locations={}
 def parse(b,at,base,where):
  values=[];stop=at;previous=None
  while True:
   assert at+4<=len(b)
   if U32(b,at)==0:stop=at+4;break
   assert at+16<=len(b);l,idx=b[at],b[at+1];off=U16(b,at+2);inum=U32(b,at+4);sz=U32(b,at+8);assert inum==0 and idx in prefix
   end=(at+16+l+3)&~3;assert end<=len(b);raw=b[at+16:at+16+l];assert b'\0' not in raw
   order=(idx,l,raw)
   if where=='block':assert previous is None or order>previous;previous=order
   name=prefix[idx]+raw.decode();assert name not in out
   value=b'' if sz==0 else b[base+off:base+off+sz];assert len(value)==sz
   if sz:assert off%4==0;values.append((base+off,sz))
   out[name]=value;locations[name]=where;at=end
  for off,sz in values:assert off>=stop and off+sz<=len(b)
  end=stop;last=None
  for off,sz in sorted(set(values)):assert off>=end;end=off+sz;last=(off,sz)
 b=r['raw'];acl=U32(b,104)+(U16(b,118)<<32 if x.inc&0x80 else 0)
 if len(b)>128:
  start=128+U16(b,128)
  if start+4<=len(b) and U32(b,start)==0xea020000:parse(b,start+4,start+4,'inode')
 if acl:
  a=x.data_block(acl);assert U32(a,0)==0xea020000 and U32(a,4)>0 and U32(a,8)==1 and a[20:32]==bytes(12)
  if x.csum:
   z=bytearray(a);want=U32(a,16);z[16:20]=bytes(4);assert crc(crc(x.seed,struct.pack('<Q',acl)),z)==want
  parse(a,32,0,'block')
 return out,locations
results=[]
for path in (base/'zs-vhd3360/ext2.raw',base/'zs-ext-xattr3403/xattrs.img'):
 x=Image(path);report=x.report();rows=[]
 for r in report['records']:
  ino=x.inode(r['inode']);a,loc=attributes(x,ino)
  listing=subprocess.check_output([str(tools/'usr/sbin/debugfs'),'-R',f'ea_list {r["path"]}',str(path)],env=env,stderr=subprocess.DEVNULL).decode()
  actual=set(re.findall(r'^\s+([A-Za-z0-9_.-]+)\s+\(\d+\)',listing,re.M))
  assert set(a)==actual,(r['path'],set(a),actual)
  for name,value in a.items():
   with tempfile.TemporaryDirectory(dir=base/'zs-ext-xattr3403')as t:
    p=pathlib.Path(t)/'attr';subprocess.run([str(tools/'usr/sbin/debugfs'),'-R',f'ea_get -f {p} {r["path"]} {name}',str(path)],env=env,capture_output=True,check=True);assert p.read_bytes()==value
   rows.append(dict(path=r['path'],inode=r['inode'],name=name,length=len(value),sha=hashlib.sha256(value).hexdigest(),location=loc[name]))
 results.append(dict(file=path.name,rows=rows))
print(json.dumps(dict(receipts=results),indent=2))
