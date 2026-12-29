import pathlib,sys,struct,hashlib,json
base=pathlib.Path(sys.argv[1]);out=base/'zs-qemu-images3364';manifest=json.load(open('studies/3364/out/result.json'));source=(out/'guest.raw').read_bytes();assert hashlib.sha256(source).hexdigest()==manifest['source_sha']
# Reuse independently qualified fixture parser, not QEMU interpretation.
s=pathlib.Path('studies/3361/images.py').read_text();saved=sys.argv[1];sys.argv[1]=str(base/'zs-vhd3360');exec(s[:s.index('results=[]')]);sys.argv[1]=saved
def vdi(b,normalize=False):
 assert len(b)>=512 and le(b,64,4)==0xbeda107f and le(b,68,4)==0x10001;headerSize=le(b,72,4);typ=le(b,76,4);flags=le(b,80,4);bm=le(b,340,4);data=le(b,344,4);sec=le(b,360,4);size=le(b,368,8);block=le(b,376,4);extra=le(b,380,4);nb=le(b,384,4);na=le(b,388,4);assert typ in (1,2) and flags==0 and b[424:456]==bytes(32),'VDI parent or unknown type';assert headerSize>=384 and 72+headerSize<=bm and bm%512==0 and data%512==0 and bm+nb*4<=data and data<=len(b);assert sec==512 and size>0 and size%512==0 and block>=512 and block&(block-1)==0 and extra==0 and nb==(size+block-1)//block and na<=nb;out=bytearray(size);seen=set();undef=0;discard=0
 for i in range(nb):
  v=le(b,bm+4*i,4);n=min(block,size-i*block)
  if v==0xffffffff:assert normalize,'VDI unspecified unallocated block';undef+=n;continue
  if v==0xfffffffe:discard+=n;continue
  assert v<na and v not in seen;seen.add(v);off=data+v*block;assert off+block<=len(b);out[i*block:i*block+n]=b[off:off+n]
 assert len(seen)==na and (typ!=2 or na==nb);return bytes(out),dict(type=typ,virtual=size,block=block,allocated=na,undefined_zero_bytes=undef,discarded_bytes=discard,host_data_offset=data)
receipts=[]
for r in manifest['receipts']:
 p=out/r['file'];b=p.read_bytes();assert sha(b)==r['wire_sha'];strict='pass'
 if r['format']=='vpc':decoded,geom=vhd(b);ext=external(p);assert ext==decoded
 elif r['format']=='vhdx':
  try:decoded,geom=vhdx(b)
  except AssertionError as e:strict='refused: '+str(e);decoded,geom=vhdx(b,True)
  ext=external(p);assert ext==decoded
 else:
  try:decoded,geom=vdi(b)
  except AssertionError as e:strict='refused: '+str(e);decoded,geom=vdi(b,True)
 assert sha(decoded)==r['logical_sha'] and len(decoded)==r['virtual'];receipts.append(dict(name=r['name'],wire_sha=r['wire_sha'],logical_sha=sha(decoded),strict=strict,geometry=geom,independent_exact=True))
print(json.dumps(dict(source_sha=manifest['source_sha'],qemu_version=manifest['version'],receipts=receipts),indent=2))
