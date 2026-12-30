"""Independent original v5 XFS inode, shortform dir, extent, timestamp and parent proof."""
import pathlib,sys,json,struct,hashlib,stat
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();u16=lambda z,p:struct.unpack_from('>H',z,p)[0];u32=lambda z,p:struct.unpack_from('>I',z,p)[0];u64=lambda z,p:struct.unpack_from('>Q',z,p)[0]
def crc32c(b):
 c=0xffffffff
 for x in b:
  c^=x
  for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 return c^0xffffffff
rows=[]
for q in json.load(open('studies/4601/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];s=b[:512];bs=u32(s,4);blocks=u64(s,8);rootino=u64(s,56);agblocks=u32(s,84);agcount=u32(s,88);sector=u16(s,102);isz=u16(s,104);inop=u16(s,106);assert s[:4]==b'XFSB' and u16(s,100)&15==5 and bs*blocks==len(b) and sector==512 and isz*inop==bs and 1<<s[123]==inop and 1<<s[124]>=agblocks
 crc=struct.unpack_from('<I',s,224)[0];assert crc32c(s[:224]+b'\0'*4+s[228:])==crc;incompat=u32(s,216);uuid=s[32:48] if not incompat&4 else s[248:264];assert u64(s,16)==0 and not incompat&16
 def physical_fsb(fsb):
  ag=fsb>>s[124];agb=fsb&((1<<s[124])-1);assert ag<agcount and agb<agblocks and ag*agblocks+agb<blocks;return (ag*agblocks+agb)*bs
 def inode(n):
  fsb=n>>s[123];off=physical_fsb(fsb)+(n&(inop-1))*isz;z=b[off:off+isz];assert z[:2]==b'IN' and z[4]==3 and u64(z,152)==n and z[160:176]==uuid;icrc=struct.unpack_from('<I',z,100)[0];assert crc32c(z[:100]+b'\0'*4+z[104:])==icrc
  flags2=u64(z,120);mode=u16(z,2);sz=u64(z,56);fmt=z[5];forkoff=z[82]*8;end=176+forkoff if forkoff else isz;assert 176<=end<=isz
  nextents=u64(z,24) if flags2&16 else u32(z,76)
  times={};rawTimes={}
  for name,at in [('access_time',32),('modification_time',40),('inode_change_time',48),('creation_time',144)]:
   raw=u64(z,at);rawTimes[name]=raw
   if flags2&8:sec=raw//10**9-2**31;ns=raw%10**9
   else:sec=struct.unpack_from('>i',z,at)[0];ns=u32(z,at+4);assert ns<10**9
   times[name]=sec*10**9+ns
  row=dict(inode=n,offset=off,mode=mode,format=fmt,size=sz,uid=u32(z,8),gid=u32(z,12),links=u32(z,16),generation=u32(z,92),flags2=flags2,nextents=nextents,crc=icrc,recordSHA=sha(z),times=times,rawTimes=rawTimes,xattrs=[],parents=[],runs=[])
  fork=z[176:end]
  if stat.S_ISREG(mode):
   assert fmt==2 and nextents*16<=len(fork);out=bytearray(sz)
   for i in range(nextents):
    a,c=struct.unpack_from('>QQ',fork,16*i);unwritten=a>>63;lo=(a>>9)&((1<<54)-1);fsb=((a&511)<<43)|(c>>21);count=c&((1<<21)-1);assert count>0
    physical=physical_fsb(fsb);assert physical+count*bs<=len(b);take=min(count*bs,max(0,sz-lo*bs));raw=b[physical:physical+take] if not unwritten else b'\0'*take;out[lo*bs:lo*bs+take]=raw;row['runs'].append(dict(logical=lo*bs,offset=physical,allocated=count*bs,bytes=take,unwritten=bool(unwritten),sha=sha(raw)))
   row['sha']=sha(out)
  elif stat.S_ISLNK(mode):
   assert fmt==1 and sz<=len(fork);row.update(targetBytes=sz,targetSHA=sha(fork[:sz]))
  elif stat.S_ISDIR(mode):
   assert fmt==1 and sz<=len(fork) and sz>=6;data=fork[:sz];count,large=data[:2];w=8 if large else 4;parent=int.from_bytes(data[2:2+w],'big');at=2+w;children=[]
   for i in range(count):
    length=data[at];saved=u16(data,at+1);name=data[at+3:at+3+length].decode();at+=3+length;typ=data[at] if incompat&1 else None;at+=bool(incompat&1);child=int.from_bytes(data[at:at+w],'big');at+=w;children.append(dict(name=name,inode=child,savedOffset=saved,type=typ))
   assert at==sz;row.update(dirParent=parent,children=children)
  else:raise ValueError(mode)
  if forkoff:
   assert z[83]==1;f=z[end:];total=u16(f,0);count=f[2];assert 4<=total<=len(f);at=4
   for i in range(count):
    nl,vl,flag=f[at:at+3];name=f[at+3:at+3+nl].decode();data=f[at+3+nl:at+3+nl+vl];at+=3+nl+vl;assert at<=total
    if flag==8:assert len(data)==12;row['parents'].append(dict(name=name,parent=u64(data,0),generation=u32(data,8),sha=sha(data)))
    else:
     prefix={0:'user.',2:'trusted.',4:'secure.'}[flag];row['xattrs'].append(dict(name=prefix+name,rawName=name,flags=flag,size=vl,sha=sha(data)))
   assert at==total
  return row
 found={};order=[]
 def walk(n,path,parent):
  r=inode(n);r.update(path=path,parent=parent);assert n not in found;found[n]=r;order.append(r)
  if stat.S_ISDIR(r['mode']):
   assert r['dirParent']==parent
   for c in r['children']:walk(c['inode'],path.rstrip('/')+'/'+c['name'],n)
 walk(rootino,'/',rootino);want={r['path']:r for r in q['rows']};assert set(want)=={r['path'] for r in order}
 for r in order:
  x=want[r['path']]
  for k in ('inode','parent','mode','uid','gid','links','times'):assert r[k]==x[k],(q['file'],r['inode'],k)
  if 'sha' in r:assert r['sha']==x['sha'] and r['size']==x['size']
  if 'targetSHA' in r:assert r['targetSHA']==x['targetSHA'] and r['targetBytes']==x['targetBytes']
  assert sorted((a['name'],a['size'],a['sha']) for a in r['xattrs'])==sorted((a['name'],a['size'],a['sha']) for a in x['xattrs'])
  if incompat&128 and r['inode']!=rootino:
   assert len(r['parents'])==1;pp=r['parents'][0];assert pp['name']==r['path'].split('/')[-1] and pp['parent']==r['parent'] and pp['generation']==found[r['parent']]['generation']
  else:assert not r['parents']
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],blockBytes=bs,blocks=blocks,sectorBytes=sector,inodeBytes=isz,rootInode=rootino,agBlocks=agblocks,agCount=agcount,incompat=incompat,superSHA=sha(s),superCRC=crc,rows=order))
print(json.dumps(dict(rows=rows),separators=(',',':')))
