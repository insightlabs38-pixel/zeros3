import pathlib,sys,tarfile,struct,json,hashlib,tempfile,subprocess,os
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448/sparse3467';tar=d/'normalized-a.tar';B=512
sha=lambda b:hashlib.sha256(b).hexdigest()
align=lambda x,n:(x+n-1)//n*n
def produce(p):
 with tarfile.open(tar)as t:infos=[t.getmember('./plain.txt'),t.getmember('./sparse.bin')]
 nodes=[dict(name='',kind=2,size=0,mode=0o40755,nid=0,links=2)]
 for info in infos:
  extents=info.sparse if info.sparse is not None else [(0,info.size)]
  extents=[(o,n)for o,n in extents if n];assert all(o>=0 and n>0 and o+n<=info.size for o,n in extents)
  chunk=B
  while all(o%(chunk*2)==0 and (n%(chunk*2)==0 or o+n==info.size)for o,n in extents) and chunk*2<=max(info.size,B)and chunk*2<=1<<30:chunk*=2
  physical=info.offset_data;physical_by_extent=[]
  for off,n in extents:
   assert physical%B==0;physical_by_extent.append((off,n,physical));physical+=n
  entries=[];i=0
  for off in range(0,info.size,chunk):
   length=min(chunk,info.size-off)
   while i<len(physical_by_extent)and physical_by_extent[i][0]+physical_by_extent[i][1]<=off:i+=1
   if i==len(physical_by_extent)or physical_by_extent[i][0]>=off+length:entries.append(struct.pack('<HHI',0,0,0xffffffff));continue
   o,n,p0=physical_by_extent[i];assert o<=off and off+length<=o+n and (p0+off-o)%B==0;entries.append(struct.pack('<HHI',0,1,(p0+off-o)//B))
  nodes.append(dict(name=info.name.removeprefix('./'),kind=1,size=info.size,mode=0o100000|info.mode,chunk=chunk,entries=b''.join(entries),phys_extents=physical_by_extent,holes=sum(a==struct.pack('<HHI',0,0,0xffffffff)for a in entries),links=1))
 pos=0
 for i,n in enumerate(nodes):n['nid']=pos//32;n['serial']=i+1;pos=align(pos+64+len(n.get('entries',b'')),32)
 rows=[(b'.',0,2),(b'..',0,2)]+[(n['name'].encode(),n['nid'],1)for n in nodes[1:]];rows.sort();names=12*len(rows);body=bytearray()
 for name,nid,kind in rows:body+=struct.pack('<QHBB',nid,names,kind,0);names+=len(name)
 for name,_,_ in rows:body+=name
 meta_start=3*B;meta_end=meta_start+align(pos,B);primary_blocks=(meta_end+B)//B;data=bytearray(primary_blocks*B);nodes[0]['size']=len(body);data[meta_end:meta_end+len(body)]=body
 for n in nodes:
  layout=0 if n['kind']==2 else 4;arg=meta_end//B if layout==0 else 32+(n['chunk']//B).bit_length()-1;h=bytearray(64);struct.pack_into('<HHHHQIIIIQII',h,0,1|layout<<1,0,n['mode'],0,n['size'],arg,n['serial'],0,0,1610000000,0,n['links']);off=meta_start + n['nid']*32;data[off:off+64]=h
  if layout==4:data[off+64:off+64+len(n['entries'])]=n['entries']
 sb=bytearray(128);struct.pack_into('<III BB H QQ IIII',sb,0,0xe0f5e1e2,0,2,9,0,0,len(nodes),1610000000,0,primary_blocks,3,0);sb[48:64]=bytes.fromhex('12345678123456789abcdef012345678');sb[64:72]=b'ZSSPARSE';struct.pack_into('<IHHH',sb,80,8,0,1,9);data[1024:1152]=sb
 dev=bytearray(128);assert tar.stat().st_size%B==0;struct.pack_into('<II',dev,64,tar.stat().st_size//B,primary_blocks);data[1152:1280]=dev;p.write_bytes(data)
 return dict(index_size=len(data),index_sha=sha(data),tar_size=tar.stat().st_size,tar_sha=sha(tar.read_bytes()),files=[dict(path=n['name'],logical=n['size'],chunk_size=n['chunk'],map_entries=len(n['entries'])//8,holes=n['holes'],physical_extents=n['phys_extents'])for n in nodes[1:]])
a=produce(d/'custom-a.idx');b=produce(d/'custom-b.idx');assert a==b
with tempfile.TemporaryDirectory(dir=d)as tmp:
 out=pathlib.Path(tmp)/'out';out.mkdir();q=subprocess.run([str(base/'zs-erofs3448/root/usr/bin/fsck.erofs'),'--device='+str(tar),'--extract='+str(out),'--no-preserve-owner',str(d/'custom-a.idx')],capture_output=True,check=True)
 for n in ['plain.txt','sparse.bin']:
  p=out/n;x=d/'source'/n;assert p.is_file()and p.stat().st_size==x.stat().st_size and sha(p.read_bytes())==sha(x.read_bytes())
 a['official_fsck_exit']=q.returncode;a['logical_sparse_sha']=sha((out/'sparse.bin').read_bytes())
print(json.dumps(a,indent=2))
