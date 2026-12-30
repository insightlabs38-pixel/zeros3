"""Independent BSD disklabel/MBR UFS1/2 original allocation, checksum and data proof."""
import pathlib,sys,json,struct,hashlib,stat
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();u16=lambda z,p:struct.unpack_from('<H',z,p)[0];u32=lambda z,p:struct.unpack_from('<I',z,p)[0];u64=lambda z,p:struct.unpack_from('<Q',z,p)[0]
def crc32c_raw(z):
 c=0xffffffff
 for x in z:
  c^=x
  for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 return c
def crc(z,at):return crc32c_raw(z[:at]+b'\0'*4+z[at+4:])
rows=[]
for q in json.load(open('studies/4615/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];v=q['version'];labelBase=q['base']-8192
 if labelBase:
  assert b[510:512]==b'\x55\xaa';part=b[446:462];start,count=struct.unpack_from('<II',part,8);assert start*512==labelBase and count*512+labelBase<=len(b);mbr=dict(start=start,sectors=count,sha=sha(b[:512]));assert b[labelBase:labelBase+count*512]==(root/'ufs1.raw').read_bytes()
 else:mbr=None
 label=b[labelBase+512:labelBase+1024];assert u32(label,0)==u32(label,132)==0x82564557 and u32(label,40)==512;np=u16(label,138);assert 1<=np<=16;check=0
 for (x,) in struct.iter_unpack('<H',label[:148+16*np]):check^=x
 assert check==0;partSize,partOff=struct.unpack_from('<II',label,148);base=labelBase+partOff*512;assert base==q['base'] and base+partSize*512<=len(b)
 sbOff=base+(8192 if v==1 else 65536);prefix=b[sbOff:sbOff+1376];sbsize=u32(prefix,104);s=b[sbOff:sbOff+sbsize];assert u32(s,1372)==(0x11954 if v==1 else 0x19540119);ncg,bs,fs,frag=struct.unpack_from('<4I',s,44);ipg,fpg=struct.unpack_from('<II',s,184);inop=u32(s,120);cgsize=u32(s,160);size=u32(s,36) if v==1 else u64(s,1080);isz=128 if v==1 else 256;assert fs*frag==bs and inop*isz==bs and size*fs==partSize*512 and s[209]==1;metack=u32(s,1308);sbCRC=None
 if metack&1:sbCRC=u32(s,1304);assert crc(s,1304)==sbCRC
 groups={}
 def cgstart(g):return g*fpg+(0 if v==2 else u32(s,24)*(g&~u32(s,28)))
 def group(g):
  assert 0<=g<ncg
  if g in groups:return groups[g]
  at=base+(cgstart(g)+u32(s,12))*fs;z=b[at:at+cgsize];assert u32(z,4)==0x90255 and u32(z,12)==g;used,free=u32(z,92),u32(z,96);assert used+(ipg+7)//8<=len(z) and free+(fpg+7)//8<=len(z);cc=None
  if metack&2:cc=u32(z,132);assert crc(z,132)==cc
  row=dict(group=g,offset=at,sha=sha(z),crc=cc,usedOffset=used,freeOffset=free);groups[g]=(row,z);return groups[g]
 def allocated(fragment,count):
  for i in range(count):
   f=fragment+i;assert f<size;g=f//fpg;index=f%fpg;q,z=group(g);assert not z[q['freeOffset']+index//8]&(1<<(index%8))
 def inode(n):
  g=n//ipg;local=n%ipg;cg,z=group(g);assert z[cg['usedOffset']+local//8]&(1<<(local%8));at=base+(cgstart(g)+u32(s,16)+(local//inop)*frag)*fs+(n%inop)*isz;raw=b[at:at+isz];assert len(raw)==isz
  cc=None
  if v==2 and metack&4:cc=u32(raw,244);assert crc(raw,244)==cc
  mode=u16(raw,0);links=u16(raw,2);uid=u32(raw,112 if v==1 else 4);gid=u32(raw,116 if v==1 else 8);nbytes=u64(raw,8 if v==1 else 16);held=u32(raw,104) if v==1 else u64(raw,24);do=40 if v==1 else 112;w=4 if v==1 else 8;ptr=lambda i:int.from_bytes(raw[do+w*i:do+w*i+w],'little')
  r=dict(inode=n,offset=at,group=g,mode=mode,links=links,uid=uid,gid=gid,size=nbytes,held=held,crc=cc,recordSHA=sha(raw),runs=[])
  if stat.S_ISLNK(mode) and nbytes<=u32(s,1320) and held==0:
   data=raw[do:do+nbytes];r.update(targetSHA=sha(data),targetBytes=len(data),inline=True);return r,data
  assert nbytes<=12*bs and all(ptr(i)==0 for i in range(12,15))
  data=bytearray()
  for i in range((nbytes+bs-1)//bs):
   fr=ptr(i);n=min(bs,nbytes-i*bs);nfr=(n+fs-1)//fs
   if fr:
    allocated(fr,nfr);physical=base+fr*fs;z=b[physical:physical+n];assert len(z)==n
   else:physical=None;z=b'\0'*n
   data.extend(z);r['runs'].append(dict(logical=i*bs,fragment=fr,offset=physical,bytes=n,sha=sha(z)))
  r['sha']=sha(data);return r,bytes(data)
 entries=[];seen=set()
 def walk(n,path,parent):
  r,data=inode(n);r.update(path=path,parent=parent);entries.append(r)
  if stat.S_ISDIR(r['mode']):
   assert n not in seen;seen.add(n);at=0;children=[]
   while at<len(data):
    ino,reclen,typ,nl=struct.unpack_from('<IHBB',data,at);assert reclen>=8 and reclen%4==0 and at+reclen<=len(data) and at//512==(at+reclen-1)//512
    if ino:
     assert nl>0 and 8+nl+1<=reclen and data[at+8+nl]==0;name=data[at+8:at+8+nl].decode();children.append(dict(name=name,inode=ino,type=typ,offset=at,reclen=reclen))
    at+=reclen
   r['children']=children;by={x['name']:x for x in children};assert by['.']['inode']==n and by['..']['inode']==parent
   for x in children:
    if x['name'] not in ('.','..'):walk(x['inode'],path.rstrip('/')+'/'+x['name'],n)
 walk(2,'/',2);want={x['path']:x for x in q['entries']};assert set(want)=={r['path'] for r in entries}
 for r in entries:
  x=want[r['path']];assert all(r[k]==x[k] for k in ('inode','uid','gid','links','size'));assert (stat.S_ISDIR(r['mode']) and x['type']=='d/d') or (stat.S_ISREG(r['mode']) and x['type']=='r/r') or (stat.S_ISLNK(r['mode']) and x['type']=='l/l')
  if x['type']=='r/r':assert r['sha']==x['sha']
  if x['type']=='l/l':assert r['targetSHA']==x['targetSHA'] and r['targetBytes']==x['targetBytes']
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],version=v,base=base,labelSHA=sha(label),labelBytes=partSize*512,mbr=mbr,superOffset=sbOff,superSHA=sha(s),superCRC=sbCRC,metaCheck=metack,groups=ncg,blockBytes=bs,fragmentBytes=fs,inodesPerGroup=ipg,fragmentsPerGroup=fpg,groupReceipts=[x[0] for x in groups.values()],rows=entries))
print(json.dumps(dict(rows=rows),separators=(',',':')))
