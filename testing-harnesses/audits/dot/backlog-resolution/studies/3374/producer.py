"""Standalone uncompressed VMDK: actual public and QEMU producer reference."""
import hashlib,json,os,pathlib,re,struct,subprocess,sys,tempfile
base=pathlib.Path(sys.argv[1]).resolve(); d=base/'zs-vmdk3374'
q=base/'zs-qemu3364/root'; env=dict(os.environ,LD_LIBRARY_PATH=f'{q}/usr/lib/x86_64-linux-gnu:{q}/lib/x86_64-linux-gnu')
def run(*a):return subprocess.check_output([str(q/'usr/bin/qemu-img'),*map(str,a)],env=env)
def digest(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for x in iter(lambda:f.read(1<<20),b''):h.update(x)
 return h.hexdigest()
def parse(p):
 with p.open('rb') as f:
  def get(off,n):f.seek(off);x=f.read(n);assert len(x)==n;return x
  h=get(0,512);assert h[:4]==b'KDMV'
  ver,flags,cap,g,ds,dn,nt,rgd,gd,over,dirty,nl,comp=struct.unpack_from('<IIQQQQIQQQB4sH',h,4)
  assert ver in (1,2) and flags in (1,3,5,7) and not dirty and not comp and nl==b'\n \r\n'
  assert cap>0 and g>0 and g&(g-1)==0 and nt>0
  desc=get(ds*512,dn*512).split(b'\0')[0].decode()
  assert re.search(r'^parentCID\s*=\s*ffffffff\s*$',desc,re.M|re.I)
  assert re.search(r'^createType\s*=\s*"monolithicSparse"\s*$',desc,re.M)
  assert not re.search(r'^parentFileNameHint\s*=',desc,re.M|re.I)
  ex=re.findall(r'^RW\s+(\d+)\s+SPARSE\s+"([^"]+)"\s*$',desc,re.M)
  assert len(ex)==1 and int(ex[0][0])==cap
  ng=(cap+g-1)//g; nd=(ng+nt-1)//nt
  regions=[(0,512),(ds*512,dn*512),(gd*512,((nd*4+511)//512)*512)]
  if flags&2:regions.append((rgd*512,regions[-1][1]))
  pd=struct.unpack(f'<{nd}I',get(gd*512,nd*4));rd=struct.unpack(f'<{nd}I',get(rgd*512,nd*4)) if flags&2 else pd
  gh=hashlib.sha256(); physical=0;zero=0;absent=0;entries=[]
  for k,(a,b) in enumerate(zip(pd,rd)):
   def gt(x):
    if not x or x==1 and flags&4:return (0,)*nt
    y=get(x*512,nt*4);regions.append((x*512,((nt*4+511)//512)*512));return struct.unpack(f'<{nt}I',y)
   pa=gt(a);pb=gt(b) if flags&2 else pa
   assert pa==pb
   for i,v in enumerate(pa):
    logical=(k*nt+i)*g*512
    if logical>=cap*512:assert v==0 or v==1 and flags&4;continue
    n=min(g*512,cap*512-logical)
    if not v or v==1 and flags&4:
     gh.update(bytes(n));absent+=n if not v else 0;zero+=n if v else 0
    else:
     assert v>=over
     regions.append((v*512,g*512));data=get(v*512,n);gh.update(data);physical+=n;entries.append((logical,v*512,n))
  end=0
  for off,n in sorted(regions):
   assert off>=end and off+n<=p.stat().st_size
   end=off+n
  return dict(version=ver,flags=flags,virtual=cap*512,grain=g*512,table_entries=nt,primary=gd,redundant=rgd,overhead=over*512,logical_sha=gh.hexdigest(),present=physical,zero=zero,absent=absent,grains=len(entries),wire_bytes=p.stat().st_size,wire_sha=digest(p))
receipts=[]
for p in [d/'ext2.vmdk',d/'producer-off.vmdk',d/'producer-on.vmdk']:
 meta=parse(p);expected=digest(base/('zs-vhd3360/ext2.raw' if p.name=='ext2.vmdk' else 'zs-qemu-images3364/guest.raw'))
 with tempfile.TemporaryDirectory(dir=d) as temp:
  raw=pathlib.Path(temp)/'raw';run('convert','-m','1','-f','vmdk','-O','raw',p,raw)
  external=digest(raw);assert external==expected==meta['logical_sha']
 meta.update(file=p.name,external_sha=external,source_sha=expected)
 receipts.append(meta)
print(json.dumps(dict(receipts=receipts,public_revision='9c59dd23901e7ba3e5e45be5f66cc34add6e5b95',qemu=run('--version').decode().splitlines()[0],qemu_source_sha=digest(d/'qemu-vmdk.c'),format_document_sha=digest(d/'libvmdk-format.adoc')),indent=2))
