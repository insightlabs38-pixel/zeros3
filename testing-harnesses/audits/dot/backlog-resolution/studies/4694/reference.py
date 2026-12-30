"""Source-qualified selected overflow range economics; no inferred page mapping."""
import pathlib,sys,json,hashlib,struct,random
import lmdb
base=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
archive=json.load(open('studies/4689/out/archives.json'))
directory=json.load(open('studies/4690/out/result.json'))['rows']
rows=[]
for source,d in zip(archive,directory):
 p=base/source['path'];z=p.read_bytes();assert sha(z)==source['sourceSHA']==d['sourceSHA'];ps=d['pageBytes'];o=d['named']['objects'];pages={x['pg']:x for x in d['pages']};u=lambda b,off:struct.unpack_from('<H',b,off)[0]
 e=lmdb.open(str(p.parent),readonly=True,lock=False,max_dbs=8);db=e.open_db(b'objects',create=False)
 with e.begin(db=db) as tx:
  keys=[k for k,v in tx.cursor() if len(v)>ps];rng=random.Random(4694);selected=rng.sample(keys,min(128,len(keys)));ranges=[];baseline=partial=total=0
  for k in selected:
   v=tx.get(k);pg=o['root'];lookup=0
   for lev in range(o['depth'],0,-1):
    b=z[pg*ps:(pg+1)*ps];assert sha(b)==pages[pg]['sha'];lookup+=ps;ns=[]
    for i in range((u(b,12)-16)//2):
     at=u(b,16+i*2);lo,hi,fl,ks=struct.unpack_from('<HHHH',b,at);key=b[at+8:at+8+ks];ns.append((key,lo,hi,fl,at+8+ks))
    if lev>1:
     x=ns[0]
     for n in ns[1:]:
      if n[0]>k:break
      x=n
     pg=x[1]|x[2]<<16|x[3]<<32
    else:
     key,lo,hi,fl,at=next(n for n in ns if n[0]==k);assert fl==1 and lo|hi<<16==len(v);pg=struct.unpack_from('<Q',b,at)[0]
   extent=pages[pg];raw=z[pg*ps:(pg+extent['span'])*ps];assert sha(raw)==extent['sha'] and raw[16:16+len(v)]==v
   digests=[sha(raw[i:i+ps]) for i in range(0,len(raw),ps)]
   for off,n in [(0,73),(ps-32,73),(len(v)//2,73),(len(v)-73,73),(len(v),0)]:
    first,last=(16+off)//ps,(16+off+n-1)//ps
    if n:
     q=b''.join(z[(pg+j)*ps:(pg+j+1)*ps] for j in range(first,last+1));assert all(sha(q[(j-first)*ps:(j-first+1)*ps])==digests[j] for j in range(first,last+1));assert q[16+off-first*ps:16+off-first*ps+n]==v[off:off+n];selectedBytes=len(q)
    else:selectedBytes=0
    baseline+=lookup+len(raw);partial+=lookup+selectedBytes;total+=n
    ranges.append(dict(key=k.hex(),offset=off,bytes=n,sha=sha(v[off:off+n]),page=pg,span=extent['span'],first=first,last=last,lookupBytes=lookup,selectedBytes=selectedBytes))
 e.close();rows.append(dict(profile=source['profile'],sourceSHA=d['sourceSHA'],queries=len(ranges),logicalBytes=total,wholeExtentInput=baseline,selectedPageInput=partial,ranges=ranges))
print(json.dumps(dict(rows=rows),separators=(',',':')))
