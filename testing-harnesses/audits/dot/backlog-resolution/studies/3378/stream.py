import os,sys,pathlib,struct,zlib,json,hashlib,subprocess,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-vmdk3374'; q=base/'zs-qemu3364/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{q}/usr/lib/x86_64-linux-gnu:{q}/lib/x86_64-linux-gnu')
def run(*a):return subprocess.check_output([str(q/'usr/bin/qemu-img'),*map(str,a)],env=env)
def sha(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
def parse(p):
 with p.open('rb')as f:
  def read(o,n):f.seek(o);b=f.read(n);assert len(b)==n;return b
  h=read(0,512);v,flags,cap,g,ds,dn,nt,rgd,gd,over,dirty,nl,comp=struct.unpack_from('<IIQQQQIQQQB4sH',h,4)
  assert h[:4]==b'KDMV' and v==3 and flags==0x30003 and not dirty and comp==1 and gd!=2**64-1
  desc=read(ds*512,dn*512).split(b'\0')[0];assert b'createType="streamOptimized"' in desc and b'parentCID=ffffffff' in desc
  ng=(cap+g-1)//g;nd=(ng+nt-1)//nt
  offsets=struct.unpack(f'<{nd}I',read(gd*512,nd*4));backup=struct.unpack(f'<{nd}I',read(rgd*512,nd*4))
  regions=[(0,over*512)];whole=hashlib.sha256();data=0;encoded=0;grains=0;max_encoded=0;last=0
  for i,(a,b) in enumerate(zip(offsets,backup)):
   t=read(a*512,nt*4);assert t==read(b*512,nt*4)
   for j,x in enumerate(struct.unpack(f'<{nt}I',t)):
    k=i*nt+j
    if k>=ng:assert x==0;continue
    n=min(g,cap-k*g)*512
    if x==0:whole.update(bytes(n));continue
    assert x>=over
    head=read(x*512,12);l,sz=struct.unpack('<QI',head);assert l==k*g and sz>0
    frame=read(x*512+12,sz);dec=zlib.decompressobj();plain=dec.decompress(frame,g*512+1)
    assert dec.eof and not dec.unused_data and not dec.unconsumed_tail and len(plain)==g*512
    whole.update(plain[:n]);data+=n;encoded+=sz;grains+=1;max_encoded=max(max_encoded,sz)
    end=((12+sz+511)//512)*512;regions.append((x*512,end));last=max(last,x*512+end)
  end=0
  for off,n in sorted(regions):assert off>=end and off+n<=p.stat().st_size;end=off+n
  assert not any(read(last,p.stat().st_size-last))
  return dict(file=p.name,wire_sha=sha(p),wire_bytes=p.stat().st_size,virtual=cap*512,logical_sha=whole.hexdigest(),grains=grains,present=data,encoded=encoded,max_encoded=max_encoded,header_gd=gd,footer_required=False,trailing_zeros=p.stat().st_size-last)
p=d/'stream.vmdk';r=parse(p);expected=sha(base/'zs-qemu-images3364/guest.raw')
with tempfile.TemporaryDirectory(dir=d)as t:
 output=pathlib.Path(t)/'raw';run('convert','-m','1','-f','vmdk','-O','raw',p,output);assert sha(output)==expected==r['logical_sha']
print(json.dumps(dict(receipt=r,source_sha=expected,producer=run('--version').decode().splitlines()[0]),indent=2))
