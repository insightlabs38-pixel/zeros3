"""Independent current LMDB 0.9 x86-64 page, named DB and duplicate tree proof."""
import pathlib,sys,struct,json,hashlib,collections
base=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();refs=json.load(open('studies/4689/out/1.7.5.json'))['rows'];archives=json.load(open('studies/4689/out/archives.json'));u16=lambda b,p:struct.unpack_from('<H',b,p)[0];u32=lambda b,p:struct.unpack_from('<I',b,p)[0];u64=lambda b,p:struct.unpack_from('<Q',b,p)[0]
def db(z,at):
 return dict(pad=u32(z,at),flags=u16(z,at+4),depth=u16(z,at+6),branch=u64(z,at+8),leaf=u64(z,at+16),overflow=u64(z,at+24),entries=u64(z,at+32),root=u64(z,at+40))
rows=[]
for source,ref in zip(archives,refs):
 z=(base/source['path']).read_bytes();assert sha(z)==source['sourceSHA']==ref['sourceSHA'];ps=u32(z,40);assert ps==4096 and len(z)%ps==0;metas=[]
 for i in (0,1):
  h=z[i*ps:(i+1)*ps];assert u64(h,0)==i and u16(h,10)==8 and u32(h,16)==0xbeefc0de and u32(h,20)==1 and u32(h,40)==ps
  metas.append(dict(page=i,sha=sha(h),mapsize=u64(h,32),free=db(h,40),main=db(h,88),last=u64(h,136),txnid=u64(h,144)))
 current=max(metas,key=lambda x:x['txnid']);assert current['txnid']==ref['info']['last_txnid'] and current['last']==ref['info']['last_pgno'] and current['page']==current['txnid']%2
 reached={0,1};pages=[];named={};subpages=0
 def page(pg):
  assert 2<=pg<=current['last'] and pg*ps+ps<=len(z) and pg not in reached;reached.add(pg);b=z[pg*ps:(pg+1)*ps];assert u64(b,0)==pg;return b
 def nodes(b,inline=False):
  flag=u16(b,10);lower,upper=u16(b,12),u16(b,14);assert 16<=lower<=upper<=len(b) and (lower-16)%2==0;count=(lower-16)//2
  if flag&32:
   k=u16(b,8);assert k and 16+k*count<=len(b);return [(b[16+i*k:16+(i+1)*k],b'',0,None) for i in range(count)]
  out=[];spans=[]
  for j in range(count):
   off=u16(b,16+2*j);assert upper<=off<=len(b)-8;lo,hi,flags,ksize=struct.unpack_from('<HHHH',b,off);key=b[off+8:off+8+ksize];assert len(key)==ksize
   if flag&1:child=lo|(hi<<16)|(flags<<32);n=8+ksize;out.append((key,b'',0,child))
   else:
    size=lo|(hi<<16);n=8+ksize+(8 if flags&1 else size);assert off+n<=len(b)
    if flags&1:
     pg=u64(b,off+8+ksize);p=page(pg);assert u16(p,10)==4;num=u32(p,12);assert num>0 and pg+num-1<=current['last'] and pg*ps+num*ps<=len(z) and size<=num*ps-16
     for k in range(pg+1,pg+num):assert k not in reached;reached.add(k)
     value=z[pg*ps+16:pg*ps+16+size];pages.append(dict(pg=pg,kind='overflow',span=num,logical=size,sha=sha(z[pg*ps:pg*ps+num*ps])))
    else:value=b[off+8+ksize:off+8+ksize+size]
    out.append((key,value,flags,None))
   spans.append((off,off+((n+1)//2)*2))
  assert all(a[1]<=c[0] for a,c in zip(sorted(spans),sorted(spans)[1:]));return out
 def walk(desc,mode):
  global subpages
  if desc['depth']==0:assert desc['entries']==0 and desc['root']==2**64-1;return []
  def rec(pg,level):
   global subpages
   b=page(pg);flag=u16(b,10);items=nodes(b);pages.append(dict(pg=pg,kind='branch' if flag&1 else 'leaf2' if flag&32 else 'leaf',sha=sha(b),items=len(items)))
   if level>1:
    assert flag==1 and items[0][0]==b'';out=[]
    for k,_,_,child in items:
     v=rec(child,level-1);out+=v
    return out
   assert flag&2 and not flag&1;out=[]
   for k,v,flags,_ in items:
    if flags&2 and flags&4:
     assert len(v)==48;sub=db(v,0);out.extend((k,x) for x,_ in walk(sub,'dups'))
    elif flags&4:
     assert not flags&1 and len(v)>=16 and u16(v,10)&64;subpages+=1;out.extend((k,x) for x,_,_,_ in nodes(v,True))
    elif flags&2:
     assert mode=='main' and len(v)==48;named[k.decode()]=db(v,0);out.append((k,v))
    else:out.append((k,v))
   return out
  out=rec(desc['root'],desc['depth']);assert len(out)==desc['entries'],(mode,len(out),desc)
  return out
 def digest(rows):
  h=hashlib.sha256();logical=0
  for k,v in rows:h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);logical+=len(k)+len(v)
  return dict(count=len(rows),logicalBytes=logical,sha=h.hexdigest())
 main=walk(current['main'],'main');catalog=[dict(name=k.decode(),bytes=len(v),sha=sha(v)) for k,v in main if k.decode() in named];assert catalog==ref['catalog']
 dbs=[dict(name='main',**digest([(k,v) for k,v in main if k.decode() not in named]))]
 for name in ('objects','fixeddups','variabledups','integer'):
  data=walk(named[name],name);dbs.append(dict(name=name,**digest(data)))
 assert dbs==[{k:v for k,v in a.items() if k!='stats'} for a in ref['dbs']]
 free=walk(current['free'],'free');freePages=set()
 for k,v in free:
  assert len(k)==8 and len(v)>=8 and len(v)%8==0;count=u64(v,0);assert len(v)==8*(count+1)
  ids=[u64(v,8+8*j) for j in range(count)];assert all(a>b for a,b in zip(ids,ids[1:]));assert not freePages.intersection(ids);freePages.update(ids)
 assert not reached&freePages and reached|freePages==set(range(current['last']+1)),(len(reached),len(freePages),current['last'])
 rows.append(dict(profile=source['profile'],sourceSHA=source['sourceSHA'],sourceBytes=len(z),pageBytes=ps,metas=metas,current=current['page'],named=named,dbs=dbs,reachablePages=len(reached),freePages=len(freePages),inlineDupSubpages=subpages,pages=pages))
print(json.dumps(dict(rows=rows),separators=(',',':')))
