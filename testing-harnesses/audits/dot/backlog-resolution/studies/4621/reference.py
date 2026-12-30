"""Independent original raw UFS1/UFS2 makefs direct/single/double indirect and link proof."""
import pathlib,sys,json,struct,hashlib,stat
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();u16=lambda z,p:struct.unpack_from('<H',z,p)[0];u32=lambda z,p:struct.unpack_from('<I',z,p)[0];u64=lambda z,p:struct.unpack_from('<Q',z,p)[0];rows=[]
for q in json.load(open('studies/4619/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];v=q['version'];s=b[8192:8192+1536];assert u32(s,1372)==(0x11954 if v==1 else 0x19540119) and u64(s,1000)==8192;ncg,bs,fs,frag=struct.unpack_from('<4I',s,44);ipg,fpg=struct.unpack_from('<II',s,184);inop=u32(s,120);cgsize=u32(s,160);size=u32(s,36) if v==1 else u64(s,1080);isz,word,db=(128,4,40) if v==1 else (256,8,112);assert fs*frag==bs and inop*isz==bs and size*fs==len(b) and s[209]==1 and u32(s,1308)==0;groups={}
 def cgstart(g):return g*fpg+(0 if v==2 else u32(s,24)*(g&~u32(s,28)))
 def group(g):
  if g in groups:return groups[g]
  assert 0<=g<ncg;at=(cgstart(g)+u32(s,12))*fs;z=b[at:at+cgsize];assert u32(z,4)==0x90255 and u32(z,12)==g;used,free=u32(z,92),u32(z,96);assert used+(ipg+7)//8<=len(z) and free+(fpg+7)//8<=len(z);row=dict(group=g,offset=at,sha=sha(z),usedOffset=used,freeOffset=free);groups[g]=(row,z);return groups[g]
 def allocated(fragment,count):
  for i in range(count):
   f=fragment+i;assert f<size;g=f//fpg;index=f%fpg;q,z=group(g);assert not z[q['freeOffset']+index//8]&(1<<(index%8))
 def inode(n):
  g,local=divmod(n,ipg);cg,z=group(g);assert z[cg['usedOffset']+local//8]&(1<<(local%8));at=(cgstart(g)+u32(s,16)+(local//inop)*frag)*fs+(n%inop)*isz;raw=b[at:at+isz];mode,links=u16(raw,0),u16(raw,2);uid=u32(raw,112 if v==1 else 4);gid=u32(raw,116 if v==1 else 8);nbytes=u64(raw,8 if v==1 else 16);held=u32(raw,104) if v==1 else u64(raw,24);ptr=lambda i:int.from_bytes(raw[db+word*i:db+word*i+word],'little');row=dict(inode=n,offset=at,group=g,mode=mode,links=links,uid=uid,gid=gid,size=nbytes,held=held,recordSHA=sha(raw),runs=[],indirect=[])
  if stat.S_ISLNK(mode) and nbytes<=u32(s,1320) and held==0:
   data=raw[db:db+nbytes];row.update(targetSHA=sha(data),targetBytes=len(data),inline=True);return row,data
  need=(nbytes+bs-1)//bs;fan=bs//word;ptrs=[ptr(i) for i in range(min(12,need))];seen=set()
  def indirect(fr,depth,take):
   assert 0<=take<=fan**depth
   if not fr:ptrs.extend([0]*take);return
   assert fr not in seen and fr%frag==0;seen.add(fr);allocated(fr,frag);raw=b[fr*fs:fr*fs+bs];assert len(raw)==bs;row['indirect'].append(dict(fragment=fr,offset=fr*fs,depth=depth,logical=len(ptrs)*bs,blocks=take,sha=sha(raw)));remaining=take
   for i in range(fan):
    if not remaining:break
    p=int.from_bytes(raw[word*i:word*i+word],'little');n=min(remaining,fan**(depth-1))
    if depth==1:assert n==1;ptrs.append(p)
    else:indirect(p,depth-1,n)
    remaining-=n
   assert remaining==0
  for d in range(1,4):
   if len(ptrs)==need:break
   indirect(ptr(11+d),d,min(need-len(ptrs),fan**d))
  assert len(ptrs)==need;data=bytearray()
  for i,fr in enumerate(ptrs):
   n=min(bs,nbytes-i*bs);nfr=(n+fs-1)//fs
   if fr:allocated(fr,nfr);off=fr*fs;z=b[off:off+n];assert len(z)==n
   else:off=None;z=b'\0'*n
   data.extend(z);row['runs'].append(dict(logical=i*bs,fragment=fr,offset=off,bytes=n,sha=sha(z)))
  row['sha']=sha(data)
  if stat.S_ISLNK(mode):row.update(targetSHA=sha(data),targetBytes=len(data),inline=False)
  return row,bytes(data)
 entries=[];seen=set();cache={}
 def walk(n,path,parent):
  if n not in cache:cache[n]=inode(n)
  r,data=cache[n];r=dict(r,path=path,parent=parent);entries.append(r)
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
 walk(2,'/',2);want={x['path']:x for x in q['files']};got={r['path']:r for r in entries if stat.S_ISREG(r['mode'])};assert set(want)==set(got)
 for path,x in want.items():assert got[path]['sha']==x['sha'] and got[path]['size']==x['bytes']
 for x in q['links']:assert next(y for y in entries if y['path']==x['path'])['targetSHA']==x['targetSHA']
 assert got['/alias']['inode']==got['/tiny']['inode'] and got['/alias']['links']==2
 rows.append(dict(file=q['file'],fileSHA=q['sourceSHA'],version=v,base=0,superOffset=8192,superSHA=sha(s),metaCheck=0,groups=ncg,blockBytes=bs,fragmentBytes=fs,inodesPerGroup=ipg,fragmentsPerGroup=fpg,groupReceipts=[x[0] for x in groups.values()],rows=entries,indirectCount=sum(len(r['indirect']) for r in entries),holeBytes=sum(x['bytes'] for r in entries for x in r['runs'] if not x['fragment'])))
print(json.dumps(dict(rows=rows),separators=(',',':')))
