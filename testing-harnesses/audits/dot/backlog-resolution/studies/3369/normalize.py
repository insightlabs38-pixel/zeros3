import pathlib,sys,struct,hashlib,json,subprocess,os,numpy as np
base=pathlib.Path(sys.argv[1]);qdir=base/'zs-qemu3364';orig=base/'zs-qemu-images3364';dest=base/'zs-qemu-normal3368';dest.mkdir(exist_ok=True);m=json.load(open('studies/3364/out/result.json'));M=1<<20;sourcePath=orig/'guest.raw';sha=lambda b:hashlib.sha256(b).hexdigest()
def fh(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(M),b''):h.update(b)
 return h.hexdigest()
assert fh(sourcePath)==m['source_sha'];exe=qdir/'root/usr/bin/qemu-img';env=dict(os.environ,LD_LIBRARY_PATH=str(qdir/'root/usr/lib/x86_64-linux-gnu')+':'+str(qdir/'root/lib/x86_64-linux-gnu'))
def run(*a):return subprocess.check_output([str(exe),*map(str,a)],env=env,stderr=subprocess.PIPE)
# Reuse control CRC and GUID primitives from exact independent proof.
s=pathlib.Path('studies/3361/images.py').read_text();save=sys.argv[1];sys.argv[1]=str(base/'zs-vhd3360');exec(s[:s.index('results=[]')]);sys.argv[1]=save
def uid(name):b=bytearray(hashlib.sha256(name.encode()).digest()[:16]);b[7]=(b[7]&15)|64;b[8]=(b[8]&63)|128;return bytes(b)
def sparsewrite(p,b):
 with p.open('wb')as f:
  f.truncate(len(b))
  for i in range(0,len(b),M):
   a=b[i:i+M]
   if any(a):f.seek(i);f.write(a)
def norm(name,fmt,b):
 b=bytearray(b)
 if fmt=='vpc':
  f=bytearray(b[-512:]);assert f[:8]==b'conectix';f[24:28]=bytes(4);f[68:84]=uid(name+'-vhd');f[64:68]=bytes(4);struct.pack_into('>I',f,64,vhd_sum(f,64));b[-512:]=f
  if be(f,60,4)==3:b[:512]=f
 elif fmt=='vhdx':
  offs=(65536,131072);hs=sorted(offs,key=lambda o:le(b,o+8,8));assert all(intact(b[o:o+4096],b'head') and b[o+48:o+64]==bytes(16)for o in offs)
  for rank,o in enumerate(hs,1):
   h=bytearray(b[o:o+4096]);struct.pack_into('<Q',h,8,rank);h[16:32]=uid(name+'-file-'+str(rank));h[32:48]=uid(name+'-data-'+str(rank));h[4:8]=bytes(4);struct.pack_into('<I',h,4,crc32c(h));b[o:o+4096]=h
  h=b[hs[-1]:hs[-1]+4096];lo,ln=le(h,72,8),le(h,68,4);b[lo:lo+ln]=bytes(ln) # inactive log is not authoritative
  rt=b[192*1024:256*1024];meta=None
  for i in range(le(rt,8,4)):
   x=rt[16+i*32:48+i*32]
   if guid(x[:16])==META:meta=le(x,16,8)
  assert meta is not None;mt=b[meta:meta+65536]
  for i in range(le(mt,10,2)):
   x=mt[32+i*32:64+i*32]
   if guid(x[:16])==ID:
    o,n=le(x,16,4),le(x,20,4);assert n==16;b[meta+o:meta+o+16]=uid(name+'-disk')
 elif fmt=='vdi':
  assert le(b,64,4)==0xbeda107f
  b[392:408]=uid(name+'-image')
  if b[408:424]!=bytes(16):b[408:424]=uid(name+'-mod')
 else:raise AssertionError(fmt)
 return b
results=[]
for r in m['receipts']:
 name,fmt,opt=r['name'],r['format'],r['options'];dig=[];p=dest/(name+'.img')
 for i in range(2):
  tmp=dest/'producer.tmp'
  if tmp.exists():tmp.unlink()
  if r.get('undefined_zero_policy'):run('create','-f',fmt,'-o',opt,tmp,'64M')
  else:run('convert','-m','1','-f','raw','-O',fmt,'-o',opt,sourcePath,tmp)
  original=tmp.read_bytes();b=norm(name,fmt,original);dig.append(sha(b))
  if i==0:sparsewrite(p,b)
  else:assert dig[0]==dig[1],(name,dig)
  tmp.unlink()
 restored=dest/'verify.raw';run('convert','-f',fmt,'-O','raw',p,restored);assert fh(restored)==r['logical_sha'];restored.unlink()
 if fmt=='vpc':a,geom=vhd(p.read_bytes());assert sha(a)==r['logical_sha'] and external(p)==a
 elif fmt=='vhdx':a,geom=vhdx(p.read_bytes(),r.get('undefined_zero_policy',False));assert sha(a)==r['logical_sha'] and external(p)==a
 else:geom={}
 results.append(dict(name=name,file=p.name,format=fmt,options=opt,wire_bytes=p.stat().st_size,allocated=p.stat().st_blocks*512,sha=dig[0],logical_sha=r['logical_sha'],virtual=r['virtual'],undefined_zero_policy=r.get('undefined_zero_policy',False),two_producers_exact=True,external_exact=True,geometry=geom))
print(json.dumps(dict(source_sha=m['source_sha'],qemu_version=m['version'],controlled_metadata_normalization=True,receipts=results),indent=2))
