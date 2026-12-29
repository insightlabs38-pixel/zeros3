import pathlib,sys,struct,uuid,hashlib,json,math
root=pathlib.Path(sys.argv[1]);sys.path.insert(0,str(root/'wheel'));import pyvhdi
sha=lambda b:hashlib.sha256(b).hexdigest();raw=(root/'ext2.raw').read_bytes();assert sha(raw)=='a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80'
def external(path):
 f=pyvhdi.file();f.open(str(path));n=f.get_media_size();b=f.read_buffer(n);f.close();assert len(b)==n;return b
def be(b,o,n):return int.from_bytes(b[o:o+n],'big')
def le(b,o,n):return int.from_bytes(b[o:o+n],'little')
def vhd_sum(b,off):
 x=bytearray(b);x[off:off+4]=bytes(4);return (~sum(x))&0xffffffff
def vhd(b):
 assert len(b)>=512 and len(b)%512==0;f=b[-512:];assert f[:8]==b'conectix' and be(f,64,4)==vhd_sum(f,64) and be(f,12,4)==0x10000;size=be(f,48,8);typ=be(f,60,4);assert size>0 and size%512==0
 if typ==2:
  assert be(f,16,8)==0xffffffffffffffff and len(b)==size+512;return b[:size],dict(type='fixed',virtual=size,allocated=size,bitmap_present_sectors=size//512)
 assert typ==3;first=b[:512];assert first[:8]==b'conectix' and be(first,64,4)==vhd_sum(first,64) and first==f;at=be(f,16,8);assert at%512==0 and at>=512 and at+1024<=len(b)-512;h=b[at:at+1024];assert h[:8]==b'cxsparse' and be(h,36,4)==vhd_sum(h,36) and be(h,24,4)==0x10000
 bat=be(h,16,8);maxent=be(h,28,4);block=be(h,32,4);assert block>=512 and block&(block-1)==0 and block%512==0 and bat%512==0 and bat>=at+1024;needed=(size+block-1)//block;assert needed<=maxent;table_end=bat+((maxent*4+511)//512)*512;assert table_end<=len(b)-512
 bm=((block//512+7)//8+511)//512*512;out=bytearray(size);ext=[];present=0;alloc=0
 for i in range(maxent):
  v=be(b,bat+i*4,4)
  if i>=needed:assert v==0xffffffff;continue
  if v==0xffffffff:continue
  off=v*512;assert off>=table_end and off+bm+block<=len(b)-512;ext.append((off,off+bm+block));alloc+=block;bits=b[off:off+bm]
  for j in range(min(block,size-i*block)//512):
   if bits[j//8]&(0x80>>(j%8)):out[i*block+j*512:i*block+(j+1)*512]=b[off+bm+j*512:off+bm+(j+1)*512];present+=1
 ext.sort();assert all(a[1]<=b[0]for a,b in zip(ext,ext[1:]));return bytes(out),dict(type='dynamic',virtual=size,block=block,table_entries=maxent,active_blocks=needed,allocated_blocks=len(ext),allocated=alloc,bitmap_present_sectors=present,bitmap_bytes=bm,extent=ext)
# CRC32C, reflected Castagnoli.
table=[]
for i in range(256):
 x=i
 for j in range(8):x=(x>>1)^0x82f63b78 if x&1 else x>>1
 table.append(x)
def crc32c(b):
 x=0xffffffff
 for c in b:x=table[(x^c)&255]^(x>>8)
 return x^0xffffffff
def intact(b,sig):
 if b[:4]!=sig:return False
 x=bytearray(b);want=le(x,4,4);x[4:8]=bytes(4);return crc32c(x)==want
def guid(b):return str(uuid.UUID(bytes_le=bytes(b)))
BAT='2dc27766-f623-4200-9d64-115e9bfd4a08';META='8b7ca206-4790-4b9a-b8fe-575f050f886e'
PARAM='caa16737-fa36-4d43-b3b6-33f0aa44e76b';SIZE='2fa54224-cd1b-4876-b211-5dbed83bf4b8';ID='beca12ab-b2e6-4523-93ef-c309e000c746';LOGIC='8141bf1d-a96f-4709-ba47-f233a8faab5f';PHYS='cda348c7-445d-4471-9cc9-e9885251c556';PARENT='a8d35f2d-b30b-454d-abf7-d3d84834ab0c';M=1<<20
def vhdx(b,zero_undefined=False):
 assert len(b)>=M and b[:8]==b'vhdxfile';hs=[(le(b,o+8,8),o,b[o:o+4096])for o in (65536,131072)if intact(b[o:o+4096],b'head')];assert hs;hs.sort(key=lambda x:x[0]);seq,off,h=hs[-1];assert len(hs)<2 or hs[0][0]!=hs[1][0] or hs[0][2]==hs[1][2];assert le(h,64,2)==0 and le(h,66,2)==1 and h[48:64]==bytes(16),'active journal not qualified'
 loglen=le(h,68,4);logoff=le(h,72,8);assert loglen>=M and loglen%M==0 and logoff>=M and logoff%M==0 and logoff+loglen<=len(b)
 regs=[b[o:o+65536]for o in (192*1024,256*1024)if intact(b[o:o+65536],b'regi')];assert regs and (len(regs)==1 or regs[0]==regs[1]);r=regs[0];n=le(r,8,4);assert n<=2047 and le(r,12,4)==0;regions={};ext=[(0,M),(logoff,logoff+loglen)]
 for i in range(n):
  x=r[16+i*32:48+i*32];g=guid(x[:16]);o=le(x,16,8);l=le(x,24,4);flags=le(x,28,4);assert g not in regions and flags&~1==0 and o>=M and o%M==0 and l>0 and l%M==0 and o+l<=len(b);assert g in (BAT,META) or not flags&1;regions[g]=(o,l);ext.append((o,o+l))
 assert BAT in regions and META in regions;ext.sort();assert all(a[1]<=b[0]for a,b in zip(ext,ext[1:]));mo,ml=regions[META];m=b[mo:mo+ml];assert m[:8]==b'metadata' and le(m,8,2)==0 and m[12:32]==bytes(20);cnt=le(m,10,2);assert cnt<=2047;meta={};parts=[]
 for i in range(cnt):
  x=m[32+i*32:64+i*32];g=guid(x[:16]);o=le(x,16,4);l=le(x,20,4);flags=le(x,24,4);assert g not in meta and flags&~7==0 and le(x,28,4)==0 and o>=65536 and l>0 and o+l<=ml;assert g in (PARAM,SIZE,ID,LOGIC,PHYS,PARENT) or not flags&4;meta[g]=m[o:o+l];parts.append((o,o+l))
 parts.sort();assert all(a[1]<=b[0]for a,b in zip(parts,parts[1:]));assert all(g in meta and len(meta[g])==n for g,n in [(PARAM,8),(SIZE,8),(ID,16),(LOGIC,4),(PHYS,4)]);block=le(meta[PARAM],0,4);flags=le(meta[PARAM],4,4);assert flags&~3==0 and not flags&2 and PARENT not in meta,'parent not qualified';size=le(meta[SIZE],0,8);logical=le(meta[LOGIC],0,4);phys=le(meta[PHYS],0,4);assert logical in (512,4096) and phys in (512,4096) and 1<<20<=block<=256<<20 and block&(block-1)==0 and size>0 and size%logical==0
 ratio=(1<<23)*logical//block;assert ratio>0;nb=(size+block-1)//block;bo,bl=regions[BAT];out=bytearray(size);allocated=0;states={};normal=0;lastIndex=0
 for i in range(nb):
  idx=i+i//ratio;lastIndex=idx;assert (idx+1)*8<=bl;v=le(b,bo+idx*8,8);state=v&7;assert v&0xffff8==0 and state in (0,1,2,3,6),'unsupported payload state';states[state]=states.get(state,0)+1;n=min(block,size-i*block)
  if state==6:
   o=(v>>20)*M;assert o>=M and o+block<=len(b);ext.append((o,o+block));out[i*block:i*block+n]=b[o:o+n];allocated+=block
  elif state==2:pass
  else:
   assert zero_undefined,'unspecified sector contents require explicit zero policy';normal+=n
 ext.sort();assert all(a[1]<=b[0]for a,b in zip(ext,ext[1:]));extra=sum(1 for i in range(lastIndex+1,bl//8)if le(b,bo+i*8,8));return bytes(out),dict(type='standalone-vhdx',virtual=size,block=block,logical_sector=logical,physical_sector=phys,flags=flags,active_sequence=seq,active_header=off,valid_headers=len(hs),valid_region_tables=len(regs),allocated=allocated,states=states,normalized_undefined_bytes=normal,unused_bat_nonzero=extra,host_bytes=len(b))
results=[]
for name,pin,parse in [('ext2.vhd','225f16a8d65ba442fbd9958606b60bb6001b33be024b90661baffd67f3210230',vhd),('ext2.vhdx','d729323aafb2a7473e39abe9382076014d99a0c16e8333b9decbd81d355b1087',vhdx)]:
 p=root/name;b=p.read_bytes();assert sha(b)==pin;out,geom=parse(b);ext=external(p);assert out==ext and out[:len(raw)]==raw and not any(out[len(raw):]);results.append(dict(file=name,sha=pin,bytes=len(b),logical_sha=sha(out),raw_prefix=True,zero_tail=len(out)-len(raw),geometry=geom,external=pyvhdi.get_version()))
# Genuine raw guest, controlled fixed VHD footer (not independent producer).
v=(root/'ext2.vhd').read_bytes();f=bytearray(v[-512:]);struct.pack_into('>Q',f,16,0xffffffffffffffff);struct.pack_into('>QQ',f,40,len(raw),len(raw));struct.pack_into('>I',f,60,2);struct.pack_into('>I',f,64,0);struct.pack_into('>I',f,64,vhd_sum(f,64));fixed=raw+f;p=root/'controlled-fixed.vhd';p.write_bytes(fixed);a,g=vhd(fixed);assert a==raw and external(p)==raw;results.append(dict(file=p.name,sha=sha(fixed),bytes=len(fixed),logical_sha=sha(a),geometry=g,controlled=True))
# Actual redundant VHDX header/region copies: one damaged copy can be
# recovered by the independently valid other copy. Both damaged refuse.
b=(root/'ext2.vhdx').read_bytes();one=bytearray(b);one[131072+10]^=1;a,g=vhdx(one);assert a==raw and g['valid_headers']==1
one=bytearray(b);one[196608+10]^=1;a,g=vhdx(one);assert a==raw and g['valid_region_tables']==1
for offsets in [(65536+10,131072+10),(196608+10,262144+10)]:
 bad=bytearray(b)
 for off in offsets:bad[off]^=1
 try:vhdx(bad)
 except AssertionError:pass
 else:raise AssertionError('damaged redundant copies accepted')
print(json.dumps(dict(repo='log2timeline/dfvfs',revision='9c59dd23901e7ba3e5e45be5f66cc34add6e5b95',raw_sha=sha(raw),wheel_sha='533572c92ea7c930363e13e93e14c8df2d259dce2d47befa0d7208fbe799bd64',results=results,header_region_redundancy_controls=True),indent=2))
