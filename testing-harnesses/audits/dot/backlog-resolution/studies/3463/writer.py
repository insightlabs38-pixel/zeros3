import pathlib,sys,os,stat,struct,hashlib,json,collections,subprocess,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448';src=d/'source';tool=d/'root/usr/bin/fsck.erofs';B=4096
sha=lambda b:hashlib.sha256(b).hexdigest()
align=lambda x,n:(x+n-1)//n*n
def crc32c(b):
 c=0xffffffff
 for z in b:
  c^=z
  for _ in range(8):c=(c>>1)^(0x82f63b78 if c&1 else 0)
 return c
def make(path):
 entries=[src,*sorted(src.rglob('*'))];by={};nodes=[];paths={}
 for p in entries:
  st=p.lstat();key=(st.st_dev,st.st_ino)
  if key not in by:
   n={'p':p,'st':st,'paths':[]};by[key]=n;nodes.append(n)
  n=by[key];n['paths'].append(p);paths[p]=n
 def xattrs(p):
  if p.is_symlink():return b''
  raw=bytearray(12)
  for key in sorted(os.listxattr(p)):
   if not key.startswith('user.'):raise ValueError(key)
   name=key[5:].encode();val=os.getxattr(p,key);entry=struct.pack('<BBH',len(name),1,len(val))+name+val;raw+=entry+bytes((-len(entry))%4)
  return bytes(raw)if len(raw)>12 else b''
 at=0
 for i,n in enumerate(nodes):
  n['nid']=at//32;n['ino']=i+1;n['xattr']=xattrs(n['p']);n['icount']=0 if not n['xattr']else (len(n['xattr'])-12)//4+1;at=align(at+64+len(n['xattr']),32)
 metab=align(at,B)
 def ftype(p):
  m=p.lstat().st_mode;return 2 if stat.S_ISDIR(m)else 7 if stat.S_ISLNK(m)else 1
 def dirbody(p):
  parent=src if p==src else p.parent;rows=[(b'.',paths[p]['nid'],2),(b'..',paths[parent]['nid'],2)]
  rows.extend((os.fsencode(q.name),paths[q]['nid'],ftype(q))for q in p.iterdir());rows.sort()
  parts=[];group=[];size=0
  def block(g,full):
   off=12*len(g);rec=bytearray();names=bytearray()
   for name,nid,typ in g:rec+=struct.pack('<QHBB',nid,off,typ,0);names+=name;off+=len(name)
   data=bytes(rec+names);return data+bytes(B-len(data))if full else data
  for row in rows:
   need=12+len(row[0]);assert need<=B
   if group and size+need>B:parts.append(block(group,True));group=[];size=0
   group.append(row);size+=need
  if group:parts.append(block(group,False))
  return b''.join(parts)
 cur=B+metab;ranges=[]
 for n in nodes:
  p=n['p'];st=n['st'];kind=ftype(p)
  if kind==2:body=dirbody(p);size=len(body)
  elif kind==7:body=os.fsencode(os.readlink(p));size=len(body)
  else:body=None;size=st.st_size
  n.update(kind=kind,body=body,size=size,block=cur//B if size else 0xffffffff)
  if size:
   if body is None:ranges.append(dict(path=str(p.relative_to(src)),offset=cur,length=size,sha=sha(p.read_bytes())))
   cur+=align(size,B)
 meta=bytearray(B+metab)
 for n in nodes:
  st=n['st'];off=B+n['nid']*32;h=bytearray(64)
  struct.pack_into('<HHHHQIIIIQII',h,0,1,n['icount'],st.st_mode,0,n['size'],n['block'],n['ino'],0,0,1610000000,0,len(n['paths'])if n['kind']!=2 else st.st_nlink)
  meta[off:off+64]=h;meta[off+64:off+64+len(n['xattr'])]=n['xattr']
 sb=bytearray(128);struct.pack_into('<III BB H QQ IIII',sb,0,0xe0f5e1e2,0,3,12,0,paths[src]['nid'],len(nodes),1610000000,0,cur//B,1,0);sb[48:64]=bytes.fromhex('12345678123456789abcdef012345678');sb[64:71]=b'ZSCORE1';meta[1024:1152]=sb
 struct.pack_into('<I',meta,1028,crc32c(meta[1024:B]))
 with path.open('wb')as f:
  f.truncate(cur);f.write(meta)
  for n in nodes:
   if not n['size']:continue
   f.seek(n['block']*B)
   if n['body'] is None:f.write(n['p'].read_bytes())
   else:f.write(n['body'])
 # Compact metadata-only body includes directory/symlink bytes and
 # zero-initialized padding; only ordinary file source spans are references.
 sparse=[]
 for n in nodes:
  if n['size']and n['body'] is not None:sparse.append(dict(offset=n['block']*B,length=n['size'],sha=sha(n['body'])))
 return dict(image=path.name,size=cur,wire_sha=sha(path.read_bytes()),metadata_bytes=len(meta)+sum(x['length'] for x in sparse),metadata_header_sha=sha(meta),source_files=len(ranges),source_bytes=sum(x['length']for x in ranges),source_ranges_sha=sha(json.dumps(ranges,sort_keys=True,separators=(',',':')).encode()),directory_symlink_ranges_sha=sha(json.dumps(sparse,sort_keys=True,separators=(',',':')).encode()),inodes=len(nodes),ranges=ranges)
a=make(d/'writer3463-a.img');b=make(d/'writer3463-b.img');assert a['wire_sha']==b['wire_sha']
with tempfile.TemporaryDirectory(dir=d)as tmp:
 out=pathlib.Path(tmp)/'out';out.mkdir();subprocess.run([str(tool),'--extract='+str(out),'--xattrs','--no-preserve-owner',str(d/a['image'])],check=True,stdout=sys.stderr,stderr=sys.stderr)
 for p in src.rglob('*'):
  q=out/p.relative_to(src);assert p.is_symlink()==q.is_symlink()
  if p.is_symlink():assert os.readlink(p)==os.readlink(q)
  elif p.is_file():assert p.read_bytes()==q.read_bytes()
  else:assert q.is_dir()
  if not p.is_symlink():assert {k:os.getxattr(p,k)for k in os.listxattr(p)}=={k:os.getxattr(q,k)for k in os.listxattr(q)}
print(json.dumps(a,indent=2,ensure_ascii=False))
