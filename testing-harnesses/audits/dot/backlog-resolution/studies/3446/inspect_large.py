import pathlib,sys,struct,json,hashlib,pyfsfat
p=pathlib.Path(sys.argv[1]);f=p.open('rb');rd=lambda o,n:(f.seek(o),f.read(n))[1];b=rd(0,512);u32=lambda b,i:struct.unpack_from('<I',b,i)[0];u64=lambda b,i:struct.unpack_from('<Q',b,i)[0]
sec=1<<b[108];cl=sec*(1<<b[109]);fat=u32(b,80)*sec;heap=u32(b,88)*sec;root=u32(b,96);count=u32(b,92)
def off(c):return heap+(c-2)*cl
def chain(n):
 seen=set();out=[]
 while n!=0xffffffff:
  assert 2<=n<count+2 and n not in seen;out.append(n);seen.add(n);n=u32(rd(fat+n*4,4),0)
 return out
rootdata=b''.join(rd(off(c),cl)for c in chain(root));bitmap=next(rootdata[i:i+32]for i in range(0,len(rootdata),32)if rootdata[i]==0x81);bm=b''.join(rd(off(c),cl)for c in chain(u32(bitmap,20)))[:u64(bitmap,24)]
i=next(i for i in range(0,len(rootdata),32)if rootdata[i]==0x85);s=rootdata[i+32:i+64];size=u64(s,24);valid=u64(s,8);first=u32(s,20);n=(size+cl-1)//cl
assert size==valid==6<<30 and s[1]==3 and all(bm[(c-2)//8]&(1<<((c-2)%8))for c in range(first,first+n))
assert all(z==255 for z in bm[(first-2+7)//8:(first-2+n)//8])
v=pyfsfat.volume();v.open(str(p));x=next(y for y in v.root_directory.sub_file_entries if y.name=='large.bin');assert x.size==size and x.number_of_extents==1
offsets=[0,4093,1234567,size//2-3,size-4099,size-9]
rows=[]
for at in offsets:
 length=min(19,size-at);a=rd(off(first)+at,length);b=x.read_buffer_at_offset(length,at);assert a==b
 rows.append(dict(offset=at,length=length,sha=hashlib.sha256(a).hexdigest()))
assert rd(off(first),10)==b'first data' and rd(off(first)+size-9,9)==b'last data'
print(json.dumps(dict(logical_image=p.stat().st_size,allocated_host=p.stat().st_blocks*512,sector=sec,cluster=cl,clusters=count,bitmap_len=len(bm),first=first,count=n,size=size,metadata_sha=hashlib.sha256(rd(0,24*sec)+rootdata+bm).hexdigest(),selected=rows),indent=2))
