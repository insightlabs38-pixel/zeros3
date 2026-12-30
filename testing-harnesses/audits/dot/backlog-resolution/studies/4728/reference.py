"""Independent original DuckDB ALP / ALPRD exact IEEE physical vectors."""
import pathlib,sys,json,struct,hashlib,duckdb,random
sha=lambda b:hashlib.sha256(b).hexdigest();U64=(1<<64)-1
def packsize(n,w):return ((n+31)//32)*4*w
def unpack(b,n,w):
 assert len(b)==packsize(n,w);v=[]
 for at in range(0,n,32):
  a=int.from_bytes(b[(at//32)*4*w:(at//32+1)*4*w],'little');v.extend((a>>(j*w))&((1<<w)-1) for j in range(min(32,n-at)))
 return v
def floatbits(v,w):return struct.pack('<d' if w==8 else '<f',v)
def f32(v):return struct.unpack('<f',struct.pack('<f',v))[0]
def segment(z,a,bs):
 w=8 if a['segment_type']=='DOUBLE' else 4;mode=a['compression'];n=a['count'];at=12288+a['block_id']*bs+8+a['block_offset'];p=z[at:12288+(a['block_id']+1)*bs];end=struct.unpack_from('<I',p)[0];p=p[:end];ng=(n+1023)//1024;mt=end-ng*4;assert mt>=4;meta=[struct.unpack_from('<I',p,end-4*(i+1))[0] for i in range(ng)]
 if mode=='ALPRD':
  rw,lw,dc=struct.unpack_from('<BBB',p,4);assert rw<8*w and lw<=3 and dc<=8;di=list(struct.unpack_from('<'+'H'*dc,p,7));head=7+dc*2
 else:head=4;rw=lw=0;di=[]
 rows=[];out=[]
 for j,start in enumerate(meta):
  stop=meta[j+1] if j+1<ng else mt;assert head<=start<stop<=mt;g=p[start:stop];k=min(1024,n-j*1024);exceptions=0;raw=False
  if mode=='ALPRD':
   ex=struct.unpack_from('<H',g)[0];pos=2
   if ex==65535:raw=True;v=[g[pos+i*w:pos+(i+1)*w] for i in range(k)];pos+=k*w
   else:
    exceptions=ex;assert ex<=k;left=unpack(g[pos:pos+packsize(k,lw)],k,lw);pos+=packsize(k,lw);right=unpack(g[pos:pos+packsize(k,rw)],k,rw);pos+=packsize(k,rw);exval=list(struct.unpack_from('<'+'H'*ex,g,pos));pos+=2*ex;expos=list(struct.unpack_from('<'+'H'*ex,g,pos));pos+=2*ex;assert len(set(expos))==ex and all(i<k for i in expos);patch=dict(zip(expos,exval));v=[]
    for i,(l,r) in enumerate(zip(left,right)):
     hi=patch[i] if i in patch else di[l];v.append(((hi<<rw)|r).to_bytes(w,'little'))
  else:
   exp=g[0];pos=1
   if exp==255:raw=True;v=[g[pos+i*w:pos+(i+1)*w] for i in range(k)];pos+=k*w
   else:
    fac,ex,base,bw=struct.unpack_from('<BHQB',g,pos);pos+=12;assert fac<=exp<=(18 if w==8 else 10) and ex<=k and bw<=64;exceptions=ex;nums=unpack(g[pos:pos+packsize(k,bw)],k,bw);pos+=packsize(k,bw);exval=[g[pos+i*w:pos+(i+1)*w] for i in range(ex)];pos+=w*ex;expos=list(struct.unpack_from('<'+'H'*ex,g,pos));pos+=2*ex;assert len(set(expos))==ex and all(i<k for i in expos);patch=dict(zip(expos,exval));v=[]
    for i,num in enumerate(nums):
     if i in patch:v.append(patch[i]);continue
     iv=(base+num)&U64;iv=iv-(1<<64) if iv>>63 else iv
     if w==8:f=float(iv)*float(10**fac)*float('1e-'+str(exp))
     else:f=f32(f32(f32(iv)*f32(10**fac))*f32(float('1e-'+str(exp))))
     v.append(floatbits(f,w))
  assert pos<=len(g) and all(len(x)==w for x in v);out+=v;rows.append(dict(offset=start,limit=stop,used=pos,count=k,raw=raw,exceptions=exceptions,sha=sha(b''.join(v))))
 assert len(out)==n;queries=[];rng=random.Random(4728)
 for off,k in [(0,min(17,n)),(max(0,min(n,1024)-8),min(41,n-max(0,min(n,1024)-8))),(max(0,n-17),min(17,n)),(n,0)]+[(i,min(127,n-i)) for i in rng.sample(range(n),min(5,n))]:
  groups=rows[off//1024:(off+k-1)//1024+1] if k else [];queries.append(dict(offset=off,count=k,sha=sha(b''.join(out[off:off+k])),physicalBytes=sum(g['limit']-g['offset'] for g in groups),groups=len(groups)))
 return out,dict(mode=mode,physicalWidth=w,rowGroup=a['row_group_id'],column=a['column_name'],start=a['start'],count=n,block=a['block_id'],offset=a['block_offset'],bytes=end,sourceSHA=sha(p),decodedSHA=sha(b''.join(out)),leftWidth=lw,rightWidth=rw,dictionary=di,vectors=rows,ranges=queries)
ordinary=pathlib.Path(sys.argv[1]);forced=pathlib.Path(sys.argv[2]);out=[]
for x in json.load(open('studies/4717/out/source.json'))['rows']:
 p=ordinary/x['file'];z=p.read_bytes();assert sha(z)==x['sourceSHA'];c=duckdb.connect(str(p),read_only=True);ref=dict(c.execute('select rowid,value from fact').fetchall());c.close();rows=[]
 for a in x['fact']:
  if a['compression'] not in ('ALP','ALPRD'):continue
  v,r=segment(z,a,x['blockSize']);checked=0
  for j,b in enumerate(v):
   rid=a['row_group_id']*x['rowGroup']+a['start']+j
   if rid not in ref or ref[rid] is None:continue
   assert b==floatbits(ref[rid],r['physicalWidth']),(x['profile'],rid,b.hex(),ref[rid]);checked+=1
  rows.append(r|dict(visibleChecked=checked))
 out.append(dict(lane='ordinary',profile=x['profile'],file=x['file'],blockSize=x['blockSize'],sourceSHA=x['sourceSHA'],rows=rows))
for x in json.load(open('studies/4727/out/source.json'))['rows']:
 p=forced/x['file'];z=p.read_bytes();assert sha(z)==x['sourceSHA'];c=duckdb.connect(str(p),read_only=True);rr=c.execute('select * from ctrl order by id').fetchall();c.close();assert sha(b''.join(struct.pack('<Qdf',i,d,f) for i,d,f in rr))==x['logicalSHA'];rows=[]
 for a in x['rows']:
  if a['compression'] not in ('ALP','ALPRD'):continue
  v,r=segment(z,a,x['blockSize']);idx=1 if a['column_name']=='f64' else 2;off=a['row_group_id']*x['rowGroup']+a['start'];expected=[floatbits(x[idx],r['physicalWidth']) for x in rr[off:off+a['count']]];assert v==expected,(x['profile'],a['column_name'],off,next((i for i,(a,b) in enumerate(zip(v,expected)) if a!=b),None));rows.append(r|dict(visibleChecked=len(v)))
 out.append(dict(lane='forced',profile=x['profile'],file=x['file'],blockSize=x['blockSize'],sourceSHA=x['sourceSHA'],rows=rows))
print(json.dumps(dict(rows=out),separators=(',',':')))
