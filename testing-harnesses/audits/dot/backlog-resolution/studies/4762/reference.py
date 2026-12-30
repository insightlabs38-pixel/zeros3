"""DuckDB-specific Roaring validity (not portable Roaring serialization)."""
import pathlib,sys,json,struct,hashlib,duckdb,collections
sys.path.insert(0,str(pathlib.Path('studies/4740').resolve()));p=pathlib.Path('studies/4740/reference.py').read_text();g={};exec(p[:p.index('\nif __name__')],g);Columns=g['Columns'];readmeta=g['readmeta'];sha=g['sha'];Stats=g['Stats'];p=pathlib.Path('studies/4753/reference.py').read_text();h={};exec(p[:p.index('\nout=run')],h);catalog=h['catalog']
def align(n,a):return (n+a-1)//a*a
def bits(p,n,w):
 size=((n+31)//32)*4*w;assert len(p)>=size;out=[]
 for i in range(0,n,32):
  x=int.from_bytes(p[i//32*4*w:(i//32+1)*4*w],'little');out.extend((x>>(j*w))&((1<<w)-1) for j in range(min(32,n-i)))
 return out,size
def decode(p,count):
 mo=struct.unpack_from('<Q',p)[0];assert 8+mo<=len(p);data=p[8:8+mo];m=p[8+mo:];ng=(count+2047)//2048;types,at=bits(m,ng,2);nr=sum(x>>1 for x in types);runs,k=bits(m[at:],nr,7);at+=k;card=list(m[at:at+ng-nr]);at+=ng-nr;assert len(card)==ng-nr;i=j=pos=0;out=[];receipts=[]
 def endpoints(count,b):
  counts=b[:8];l=[]
  for seg,num in enumerate(counts):l.extend([seg*256]*num)
  assert len(l)<=count and count-len(l)<=1
  if len(l)<count:l.append(2048)
  return [base+val for base,val in zip(l,b[8:8+count])]
 for group,t in enumerate(types):
  n=min(2048,count-group*2048);run=t>>1;inv=t&1;v=[True]*n;start=pos
  if run:
   num=runs[i];i+=1;assert num<124
   if num<4:
    pos=align(pos,4);start=pos;end=pos+num*4;rr=[]
    for k in range(num):
     a,b=struct.unpack_from('<HH',data,pos+4*k);rr.append((a,a+1+b))
    mode='run16'
   else:
    end=pos+8+2*num;z=endpoints(2*num,data[pos:end]);rr=list(zip(z[::2],z[1::2]));mode='run8'
   prev=0
   for k,(a,b) in enumerate(rr):
    assert prev<=a<b<=n+(num<4 and k==num-1);assert a<n;v[a:min(n,b)]=[False]*(min(n,b)-a);prev=b
  else:
   num=card[j];j+=1
   if num==249:
    pos=align(pos,8);start=pos;end=pos+align(n,64)//8;v=[bool(data[pos+k//8]>>(k%8)&1) for k in range(n)];mode='bitmap'
   else:
    assert num<248;v=[not bool(inv)]*n if not inv else [True]*n
    if not inv:v=[False]*n
    if num<8:
     pos=align(pos,2);start=pos;end=pos+num*2;arr=[struct.unpack_from('<H',data,pos+2*k)[0] for k in range(num)];mode='array16'
    else:
     end=pos+8+num;arr=endpoints(num,data[pos:end]);mode='array8'
    assert arr==sorted(set(arr)) and all(x<n for x in arr)
    for x in arr:v[x]=not bool(inv)
  assert end<=len(data);pos=end;out+=v;receipts.append(dict(mode=mode,inverted=bool(inv),count=n,entries=num,offset=8+start,bytes=end-start,validitySHA=sha(bytes(v)),sourceSHA=sha(data[start:end])))
 assert pos<=len(data) and len(out)==count,(pos,len(data),count,receipts);return out,8+mo+at,receipts,len(data)-pos
out=[];root=pathlib.Path(sys.argv[1]);forManifest=int(sys.argv[2])
for a in json.load(open(f'studies/{forManifest}/out/source.json')):
 z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];c=duckdb.connect(str(root/a['file']),read_only=True);x=catalog(z)[0];p=x['tablePointer'];stats=Stats(readmeta(z,p['pointer'],p['offset'])).table(x['columns']);rows=[]
 for rid,rg in enumerate(stats['groups']):
  for i,(col,p) in enumerate(zip(x['columns'],rg['dataPointers'])):
   if i==0:continue
   q=Columns(readmeta(z,p['pointer'],p['offset'])).column(col['type']);atrow=rg['start'];name=col['name'];values=dict(c.execute('select rowid,'+name+' is not null from t where rowid>=? and rowid<?',[rg['start'],rg['start']+rg['count']]).fetchall())
   for j,s in enumerate(q['children'][0]['segments']):
    n=s['count'];b=s['block'];codec=s['codec'];
    if codec==13:
     at=12288+b['block']*65536+8+b['offset'];p=z[at:12288+(b['block']+1)*65536];valid,used,containers,padding=decode(p,n);assert valid==[values[k] for k in range(atrow,atrow+n)];assert s['byteSize'] is None or s['byteSize']==used,(a['profile'],name,s['byteSize'],used);rows.append(dict(rowGroup=rid,column=i,name=name,start=atrow,count=n,block=b['block'],offset=b['offset'],bytes=used,sourceSHA=sha(p[:used]),validitySHA=sha(bytes(valid)),padding=padding,containers=containers,ranges=[dict(offset=off,count=k,sha=sha(bytes(valid[off:off+k])),physicalBytes=sum(q['bytes'] for q in containers[off//2048:(off+k-1)//2048+1]) if k else 0) for off,k in [(0,min(17,n)),(max(0,min(n,2048)-8),min(41,n-max(0,min(n,2048)-8))),(max(0,n-17),min(17,n)),(n,0),(n//2,min(37,n-n//2))]]))
    atrow+=n
 c.close();out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],rows=rows))
print(json.dumps(out,separators=(',',':')))
