import pathlib,sys,os,stat,struct,hashlib,json,subprocess,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448';src=pathlib.Path(sys.argv[2]);tag=sys.argv[3];B=4096
sha=lambda b:hashlib.sha256(b).hexdigest()
align=lambda x,n:(x+n-1)//n*n
def crc32c(b):
 c=0xffffffff
 for z in b:
  c^=z
  for _ in range(8):c=(c>>1)^(0x82f63b78 if c&1 else 0)
 return c
def generate(p):
 by={};paths={};nodes=[]
 for q in [src,*sorted(src.rglob('*'))]:
  st=q.lstat();key=(st.st_dev,st.st_ino)
  if key not in by:n={'p':q,'st':st,'paths':[],'nid':0};by[key]=n;nodes.append(n)
  n=by[key];n['paths'].append(q);paths[q]=n
 def kind(q):return 2 if q.is_dir()and not q.is_symlink()else 7 if q.is_symlink()else 1
 def xattrs(q):
  if q.is_symlink():return b''
  out=bytearray(12)
  for key in sorted(os.listxattr(q)):
   assert key.startswith('user.');nm=key[5:].encode();v=os.getxattr(q,key);r=struct.pack('<BBH',len(nm),1,len(v))+nm+v;out+=r+bytes((-len(r))%4)
  return bytes(out)if len(out)>12 else b''
 def directory(q):
  parent=src if q==src else q.parent;rows=[(b'.',paths[q]['nid'],2),(b'..',paths[parent]['nid'],2)];rows.extend((os.fsencode(z.name),paths[z]['nid'],kind(z))for z in q.iterdir());rows.sort();parts=[];group=[];size=0
  def block(g,full):
   off=12*len(g);r=bytearray();names=bytearray()
   for n,nid,t in g:r+=struct.pack('<QHBB',nid,off,t,0);names+=n;off+=len(n)
   z=bytes(r+names);return z+bytes(B-len(z))if full else z
  for row in rows:
   k=12+len(row[0])
   if group and size+k>B:parts.append(block(group,True));group=[];size=0
   group.append(row);size+=k
  if group:parts.append(block(group,False))
  return b''.join(parts)
 for i,n in enumerate(nodes):
  q=n['p'];t=kind(q);a=xattrs(q);length=len(directory(q))if t==2 else len(os.fsencode(os.readlink(q)))if t==7 else n['st'].st_size
  n.update(kind=t,attrs=a,size=length,ino=i+1,icount=0 if not a else (len(a)-12)//4+1)
 at=0;inline_count=0;inline_bytes=0;pad_before=0;pool={};chosen=0;zeros=0;reused=0;chunk_rows=0
 for n in nodes:
  body=64+len(n['attrs']);tail=n['size']%B;plain_end=align(at+body,32);choice=at
  inline_end=plain_end;inline_tail=0
  if tail and body+tail<=B:
   if at%B+body+tail>B:choice=align(at,B)
   candidate_end=align(choice+body+tail,32)
   if candidate_end-plain_end<B:inline_end=candidate_end;inline_tail=tail
  # Exact padded 4KiB bytes. The reference map stores full keys, not only
  # digests, so hash collision cannot introduce a wrong reference.
  if n['kind']==1 and n['size']>=65536:
   content=n['p'].read_bytes();best=None
   for shift in range(0,9):
    chunk=B<<shift;z=bytes(chunk);cs=[content[i:i+chunk].ljust(chunk,b'\0')for i in range(0,len(content),chunk)]
    new={x for x in cs if x!=z and x not in pool};ce=align(at+body+4*len(cs),32);cost=ce-at+chunk*len(new)
    # Exact raw bytes first, smaller physical read granularity on ties.
    if cost<inline_end-at+align(n['size']-inline_tail,B) and (best is None or (cost,shift)<(best[0],best[1])):best=(cost,shift,cs,new,ce)
   if best is not None:
    _,shift,cs,new,ce=best;chunk=B<<shift;z=bytes(chunk)
    n['layout']=4;n['nid']=at//32;n['inline']=0;n['chunks']=cs;n['shift']=shift;at=ce;chosen+=1;chunk_rows+=len(cs);zeros+=sum(x==z for x in cs)
    reused+=sum(x!=z for x in cs)-len(new)
    for x in cs:
     if x!=z and x not in pool:pool[x]=None
    continue
  if inline_tail:n['layout']=2;n['nid']=choice//32;n['inline']=tail;pad_before+=choice-at;at=inline_end;inline_count+=1;inline_bytes+=tail;continue
  n['layout']=0;n['nid']=at//32;n['inline']=0;at=plain_end
 metab=align(at,B);cursor=B+metab;source_ranges=[]
 for n in nodes:
  if n['layout']==4: n['block']=n['shift'];continue
  data=n['size']-n['inline'];n['block']=cursor//B if data else 0xffffffff
  if data:cursor+=align(data,B)
 for x in pool:pool[x]=cursor//B;cursor+=len(x)
 meta=bytearray(B+metab);body_writes=[(b*B,x) for x,b in pool.items()]
 for n in nodes:
  q=n['p'];s=n['st'];k=n['kind'];size=n['size'];off=B+n['nid']*32;h=bytearray(64);struct.pack_into('<HHHHQIIIIQII',h,0,1|n['layout']<<1,n['icount'],s.st_mode,0,size,n['block'],n['ino'],0,0,1610000000,0,len(n['paths'])if k!=2 else s.st_nlink)
  meta[off:off+64]=h;meta[off+64:off+64+len(n['attrs'])]=n['attrs']
  if n['layout']==4:
   a=off+64+len(n['attrs']);meta[a:a+4*len(n['chunks'])]=b''.join(struct.pack('<I',pool.get(x,0xffffffff))for x in n['chunks']);continue
  if size==0:continue
  content=directory(q)if k==2 else os.fsencode(os.readlink(q))if k==7 else q.read_bytes();assert len(content)==size
  full=size-n['inline']
  if full:body_writes.append((n['block']*B,content[:full]))
  if n['inline']:
   tail_at=off+64+len(n['attrs']);meta[tail_at:tail_at+n['inline']]=content[full:]
  if k==1:
   if full:source_ranges.append(dict(path=str(q.relative_to(src)),source_offset=0,offset=n['block']*B,length=full))
   if n['inline']:source_ranges.append(dict(path=str(q.relative_to(src)),source_offset=full,offset=off+64+len(n['attrs']),length=n['inline']))
 sb=bytearray(128);struct.pack_into('<III BB H QQ IIII',sb,0,0xe0f5e1e2,0,3,12,0,paths[src]['nid'],len(nodes),1610000000,0,cursor//B,1,0);sb[48:64]=bytes.fromhex('12345678123456789abcdef012345678');sb[64:71]=b'ZSCORE4';struct.pack_into('<I',sb,80,4 if chosen else 0);meta[1024:1152]=sb;struct.pack_into('<I',meta,1028,crc32c(meta[1024:B]))
 with p.open('wb')as f:
  f.truncate(cursor);f.write(meta)
  for off,data in body_writes:f.seek(off);f.write(data)
 return dict(file=p.name,size=cursor,chunked_inodes=chosen,chunk_rows=chunk_rows,hole_rows=zeros,reused_rows=reused,unique_chunk_blocks=sum(len(x)//B for x in pool),chunk_profiles=[dict(path=str(n['p'].relative_to(src)),chunk=B<<n['shift'],rows=len(n['chunks']))for n in nodes if n['layout']==4],wire_sha=sha(p.read_bytes()),metadata_zone=len(meta),inline_inodes=inline_count,inline_bytes=inline_bytes,placement_padding=pad_before,source_range_count=len(source_ranges),source_bytes=sum(r['length']for r in source_ranges),source_ranges_sha=sha(json.dumps(source_ranges,sort_keys=True,separators=(',',':')).encode()),inodes=len(nodes))
a=generate(d/f'adaptive3497-{tag}-a.img');b=generate(d/f'adaptive3497-{tag}-b.img');assert a['wire_sha']==b['wire_sha']
with tempfile.TemporaryDirectory(dir=d)as tmp:
 out=pathlib.Path(tmp)/'out';out.mkdir();subprocess.run([str(d/'root/usr/bin/fsck.erofs'),'--extract='+str(out),'--xattrs','--no-preserve-owner',str(d/a['file'])],check=True,stdout=sys.stderr,stderr=sys.stderr)
 for p in src.rglob('*'):
  q=out/p.relative_to(src);assert p.is_symlink()==q.is_symlink()
  if p.is_symlink():assert os.readlink(p)==os.readlink(q)
  elif p.is_file():assert p.read_bytes()==q.read_bytes()
  else:assert q.is_dir()
  if not p.is_symlink():assert {k:os.getxattr(p,k)for k in os.listxattr(p)}=={k:os.getxattr(q,k)for k in os.listxattr(q)}
print(json.dumps(a,indent=2))
