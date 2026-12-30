"""Independent actual v5 XFS block and single-leaf directory index proof."""
import pathlib,sys,json,struct,hashlib,stat
root=pathlib.Path(sys.argv[1]);meta=json.load(open('studies/4609/out/result.json'));ext=json.load(open('studies/4610/out/result.json'));p=root/meta['file'];sha=lambda b:hashlib.sha256(b).hexdigest();u16=lambda z,p:struct.unpack_from('>H',z,p)[0];u32=lambda z,p:struct.unpack_from('>I',z,p)[0];u64=lambda z,p:struct.unpack_from('>Q',z,p)[0]
def crc32c(b):
 c=0xffffffff
 for x in b:
  c^=x
  for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 return c^0xffffffff
def namehash(z):
 h=0
 for c in z:h=((h<<7)|(h>>25))&0xffffffff;h^=c
 return h
def fsha(f):
 h=hashlib.sha256();f.seek(0)
 for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
f=p.open('rb');assert fsha(f)==meta['sourceSHA']==ext['fileSHA'];f.seek(0);s=f.read(512);bs=u32(s,4);agblocks=u32(s,84);agcount=u32(s,88);isz=u16(s,104);assert s[192]==0 and u32(s,216)&1
def fsb_offset(fsb):
 ag=fsb>>s[124];agb=fsb&((1<<s[124])-1);assert ag<agcount and agb<agblocks;return (ag*agblocks+agb)*bs
def read(off,n):f.seek(off);z=f.read(n);assert len(z)==n;return z
rows=[]
for q in ext['rows']:
 if not stat.S_ISDIR(q['mode']) or q['format']!=2:continue
 z=read(q['inodeOffset'],isz);assert sha(z)==q['recordSHA'];flags=u64(z,120);n=u64(z,24) if flags&16 else u32(z,76);assert n>0 and n*16<=isz-176
 nodes={};runs=[]
 for i in range(n):
  a,c=struct.unpack_from('>QQ',z,176+16*i);lo=(a>>9)&((1<<54)-1);fsb=((a&511)<<43)|(c>>21);cnt=c&((1<<21)-1);assert a>>63==0 and cnt>0;off=fsb_offset(fsb);runs.append(dict(logical=lo*bs,offset=off,blocks=cnt))
  for j in range(cnt):assert lo+j not in nodes;nodes[lo+j]=(off+j*bs,read(off+j*bs,bs))
 leafOffset=(1<<35)//bs;isBlock=len(nodes)==1;data=[];index=[];indexes=[];bests=[]
 for logical,(off,b) in sorted(nodes.items()):
  if logical>=leafOffset:continue
  magic=u32(b,0);assert magic==(0x58444233 if isBlock else 0x58444433);assert struct.unpack_from('<I',b,4)[0]==crc32c(b[:4]+b'\0'*4+b[8:]) and u64(b,8)==off//512 and b[24:40]==s[32:48] and u64(b,40)==q['inode']
  if isBlock:count,stale=struct.unpack_from('>II',b,bs-8);limit=bs-8-8*count;index=[dict(hash=u32(b,limit+8*i),address=u32(b,limit+8*i+4)) for i in range(count)];assert stale==sum(x['address']==0 for x in index)
  else:limit=bs
  at=64;free=[];ent=[]
  while at<limit:
   if u16(b,at)==65535:
    n=u16(b,at+2);assert n>=8 and n%8==0 and at+n<=limit and u16(b,at+n-2)==at;free.append((at,n));at+=n;continue
   ino=u64(b,at);nl=b[at+8];n=(8+1+nl+1+2+7)&~7;assert nl>0 and at+n<=limit and u16(b,at+n-2)==at;raw=b[at+9:at+9+nl];name=raw.decode();typ=b[at+9+nl];address=(logical*bs+at)//8;ent.append(dict(name=name,inode=ino,type=typ,address=address,hash=namehash(raw),offset=at));at+=n
  assert at==limit;best=[struct.unpack_from('>HH',b,48+i*4) for i in range(3)];assert [n for _,n in best]==sorted([n for _,n in free],reverse=True)[:3]+[0]*max(0,3-len(free));assert all((a,n) in free or a==n==0 for a,n in best);bests.append(best[0][1]);data.extend(ent);indexes.append(dict(logical=logical*bs,offset=off,magic=magic,crc=struct.unpack_from('<I',b,4)[0],sha=sha(b),entries=ent,bestFree=best))
 if not isBlock:
  assert set(i for i in nodes if i<leafOffset)==set(range(len(bests)))
  off,b=nodes[leafOffset];assert u16(b,8)==0x3ebe and u32(b,0)==u32(b,4)==0 and struct.unpack_from('<I',b,12)[0]==crc32c(b[:12]+b'\0'*4+b[16:]) and u64(b,16)==off//512 and b[32:48]==s[32:48] and u64(b,48)==q['inode']
  count,level=struct.unpack_from('>HH',b,56);assert level==1 and count>0 and 64+8*count<=bs
  pointers=[dict(hash=u32(b,64+8*i),before=u32(b,68+8*i)) for i in range(count)];assert all(a['hash']<=c['hash'] for a,c in zip(pointers,pointers[1:]));indexes.append(dict(logical=leafOffset*bs,offset=off,magic=0x3ebe,crc=struct.unpack_from('<I',b,12)[0],sha=sha(b),pointers=pointers))
  seen={leafOffset}
  for i,t in enumerate(pointers):
   at=t['before'];assert at>leafOffset and at<2*leafOffset and at not in seen;seen.add(at);off,b=nodes[at];assert u16(b,8)==0x3dff and struct.unpack_from('<I',b,12)[0]==crc32c(b[:12]+b'\0'*4+b[16:]) and u64(b,16)==off//512 and b[32:48]==s[32:48] and u64(b,48)==q['inode']
   back=pointers[i-1]['before'] if i else 0;forward=pointers[i+1]['before'] if i+1<len(pointers) else 0;assert u32(b,0)==forward and u32(b,4)==back
   count,stale=struct.unpack_from('>HH',b,56);assert count>0 and 64+8*count<=bs
   ix=[dict(hash=u32(b,64+8*j),address=u32(b,68+8*j)) for j in range(count)];assert stale==sum(x['address']==0 for x in ix) and ix[-1]['hash']==t['hash'];index.extend(ix);indexes.append(dict(logical=at*bs,offset=off,magic=0x3dff,crc=struct.unpack_from('<I',b,12)[0],sha=sha(b),forward=forward,back=back,entries=ix))
  freeAt=2*leafOffset;off,b=nodes[freeAt];assert u32(b,0)==0x58444633 and struct.unpack_from('<I',b,4)[0]==crc32c(b[:4]+b'\0'*4+b[8:]) and u64(b,8)==off//512 and b[24:40]==s[32:48] and u64(b,40)==q['inode'];first,valid,used=struct.unpack_from('>III',b,48);assert first==0 and valid==used==len(bests) and 64+2*valid<=bs;assert [u16(b,64+2*j) for j in range(valid)]==bests;indexes.append(dict(logical=freeAt*bs,offset=off,magic=0x58444633,crc=struct.unpack_from('<I',b,4)[0],sha=sha(b),bestFree=bests));assert set(nodes)==set(range(len(bests)))|seen|{freeAt}
 assert all(a['hash']<=c['hash'] for a,c in zip(index,index[1:]));actual={(x['address'],x['hash']) for x in index if x['address']};assert len(actual)==len(data) and actual=={(x['address'],x['hash']) for x in data}
 by={x['name']:x for x in data};assert by['.']['inode']==q['inode'] and by['..']['inode']==q['parent'];prefix=q['path']+'/';wanted={x['path'][len(prefix):]:x for x in ext['rows'] if x['parent']==q['inode']};assert set(wanted)==set(by)-{'.','..'}
 for name,x in wanted.items():assert by[name]['inode']==x['inode']
 rows.append(dict(path=q['path'],inode=q['inode'],parent=q['parent'],runs=runs,blocks=indexes,entries=data,index=index))
f.close();print(json.dumps(dict(fileSHA=meta['sourceSHA'],rows=rows,entries=sum(len(x['entries']) for x in rows)),separators=(',',':')))
