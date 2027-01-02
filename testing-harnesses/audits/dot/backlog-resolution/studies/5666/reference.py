import collections,gzip,json,sqlite3,sys,random,struct,zlib,hashlib,time,tempfile,os,bisect
from pathlib import Path
src=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
rows=[json.loads(x) for x in gzip.open(src,'rt')];assert len(rows)==21559
def atom(i,nullable=False):
 q=rows[i];return(q['project'],None if nullable else q['t'],None if nullable else q['v'])
def pack(s):
 b=s.encode();return struct.pack('>H',len(b))+b
def ordered(x):return struct.pack('>Q',(x+(1<<63))&((1<<64)-1))
def var(x):
 assert x>=0;b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def unvar(b,i):
 x=0;shift=0
 while i<len(b)and shift<70:
  v=b[i];i+=1;x|=(v&127)<<shift
  if v<128:return x,i
  shift+=7
 raise ValueError('varint')
def comp(b):
 c=zlib.compress(b,6)
 return (b'Z'+c)if len(c)<len(b)else(b'R'+b)
def decomp(b):
 assert b[:1] in (b'R',b'Z')
 return zlib.decompress(b[1:])if b[:1]==b'Z'else b[1:]
def groups():
 return collections.defaultdict(lambda:[0,collections.Counter(),collections.Counter()])
def apply(g,row,sign):
 p,t,v=row;a=g[p];a[0]+=sign
 for i,x in ((1,t),(2,v)):
  if x is not None:
   a[i][x]+=sign;assert a[i][x]>=0
   if not a[i][x]:del a[i][x]
 assert a[0]>=0
 if not a[0]:assert not a[1]and not a[2];del g[p]
def answers(g):
 return sorted((p,n,sum(v.values()),sum(x*c for x,c in v.items())if v else None,min(t)if t else None,max(t)if t else None,len(v))for p,(n,t,v)in g.items())
def payload(c):
 a=bytearray(var(len(c)))
 for x,n in sorted(c.items()):a+=ordered(x)+var(n)
 return bytes(a)
def parse_payload(b):
 n,i=unvar(b,0);c={}
 for _ in range(n):
  assert i+8<=len(b);x=struct.unpack_from('>Q',b,i)[0]-(1<<63);i+=8;v,i=unvar(b,i);assert v>0 and x not in c;c[x]=v
 assert i==len(b);return c
def bucket(x,mode):
 if mode=='flat':return b''
 if mode.startswith('hash'):
  n=int(mode[4:]);return struct.pack('>H',int.from_bytes(hashlib.blake2b(ordered(x),digest_size=8).digest(),'big')%n)
 if mode=='range64':
  # Fixed value geometry from the original source's per-field span, not population.
  return struct.pack('>q',x//range_width[cur_field])
 if mode.startswith('quant'):
  return struct.pack('>H',bisect.bisect_right(cuts[mode].get((cur_group,cur_field),()),x))
 if mode=='fine':return ordered(x)
 raise ValueError(mode)
modes=['flat','range64','quant16','quant64','quant256','quantauto']
def make(g,mode):
 global cur_field,cur_group
 d={}
 for p,(n,t,v)in g.items():
  pre=pack(p)
  cur_group=p
  d[pre+b'S']=comp(var(n))
  for role,c in ((b'T',t),(b'V',v)):
   cur_field=role;buckets=collections.defaultdict(dict)
   if mode.startswith('quant'):
    # Real immutable producer-derived cuts are explicitly stored and charged.
    d[pre+role+b'C']=comp(b''.join(ordered(x)for x in cuts[mode].get((p,role),())))
   for x,k in c.items():buckets[bucket(x,mode)][x]=k
   for k,parts in buckets.items():
    d[pre+role+k]=comp(payload(parts))
 return d
def decode(d,mode):
 g=groups()
 for k,b in d.items():
  n=struct.unpack_from('>H',k)[0];p=k[2:2+n].decode();kind=k[2+n:3+n];a=g[p];b=decomp(b)
  if kind==b'S':a[0],i=unvar(b,0);assert i==len(b)
  elif mode.startswith('quant') and k[3+n:]==b'C':
   assert b==b''.join(ordered(x)for x in cuts[mode].get((p,kind),()))
  else:
   assert kind in (b'T',b'V');m=a[1 if kind==b'T'else 2];q=parse_payload(b);assert not(m.keys()&q.keys());m.update(q)
 assert all(n>0 and sum(t.values())<=n and sum(v.values())<=n for n,t,v in g.values())
 return g
def open_db(p):
 c=sqlite3.connect(p);c.execute('pragma journal_mode=WAL');c.execute('pragma synchronous=FULL');c.execute('pragma page_size=4096');c.execute('create table records(k blob primary key,v blob not null) without rowid');c.commit();c.execute('pragma wal_checkpoint(TRUNCATE)');return c
def persist(c,old,new,p):
 sets=[(k,v)for k,v in new.items()if old.get(k)!=v];deletes=[k for k in old if k not in new]
 start=time.monotonic_ns();c.execute('begin immediate');c.executemany('delete from records where k=?',((k,)for k in sorted(deletes)));c.executemany('insert into records values(?,?) on conflict(k) do update set v=excluded.v',sorted(sets));c.commit();elapsed=time.monotonic_ns()-start
 wal=Path(str(p)+'-wal').stat().st_size
 actual=dict(c.execute('select k,v from records'));assert actual==new
 c.execute('pragma wal_checkpoint(TRUNCATE)')
 return len(sets),len(deletes),sum(len(k)+len(v)for k,v in sets)+sum(len(k)for k in deletes),wal,p.stat().st_size,elapsed
seed=5665;rng=random.Random(seed)
for base in (8192,16384):
 with tempfile.TemporaryDirectory(prefix='agg5665-',dir='/tmp')as tmp:
  t=Path(tmp);source=sqlite3.connect(':memory:');source.execute('create table src(id integer primary key,p text,t integer,v integer)')
  active={i:atom(i,i%97==0)for i in range(base)}
  source.executemany('insert into src values(?,?,?,?)',((i,*v)for i,v in active.items()));source.commit()
  g=groups()
  for v in active.values():apply(g,v,1)
  range_width={role:max(1,(max(v)-min(v))//64+1) for role,v in ((b'T',[x[1]for x in active.values()if x[1]is not None]),(b'V',[x[2]for x in active.values()if x[2]is not None]))}
  cuts={}
  for mode in modes:
   if not mode.startswith('quant'):continue
   cuts[mode]={}
   for p,(_,tc,vc) in g.items():
    for role,c in ((b'T',tc),(b'V',vc)):
     vs=sorted(c);n=(max(1,min(256,(len(vs)+127)//128))if mode=='quantauto'else int(mode[5:]))
     cuts[mode][p,role]=sorted(set(vs[len(vs)*i//n]for i in range(1,n)))if vs else []
  paths={m:t/(m+'.db')for m in modes};db={m:open_db(paths[m])for m in modes};old={m:{}for m in modes};seen={m:set()for m in modes}
  for epoch in range(7):
   edits=[]
   if epoch:
    size=[0,32,256,1024,32,256,1024][epoch];keys=sorted(active)
    chosen=(keys[:size]if epoch<4 else rng.sample(keys,min(size,len(keys))))
    for j,k in enumerate(chosen):
     v=active[k];apply(g,v,-1)
     if epoch==4 or (epoch==6 and j%4==0):
      del active[k];source.execute('delete from src where id=?',(k,));edits.append(k);continue
     at=(base+epoch*733+j*17)%len(rows);w=atom(at,(j%13==0));active[k]=w;source.execute('update src set p=?,t=?,v=? where id=?',(*w,k));apply(g,w,1);edits.append(k)
    if epoch==5:
     for j in range(32):
      k=base+j;w=atom((base+128+j)%len(rows),j%5==0);active[k]=w;source.execute('insert into src values(?,?,?,?)',(k,*w));apply(g,w,1);edits.append(k)
    source.commit()
   oracle=source.execute('select p,count(*),count(v),sum(v),min(t),max(t),count(distinct v) from src group by p order by p').fetchall();assert answers(g)==oracle
   for m in modes:
    d=make(g,m);assert answers(decode(d,m))==oracle
    a=persist(db[m],old[m],d,paths[m]);fresh=sum(len(k)+len(v)for k,v in d.items());ever=sum(len(k)+len(v)for k,v in d.items()if (k,v)not in seen[m]);seen[m].update(d.items())
    print('base',base,'epoch',epoch,'edits',len(edits),'mode',m,'records',len(d),'fullB',fresh,'put/delete/deltaB/walB/dbB/ns',*a,'newImmutableB',ever,'exact',flush=True);old[m]=d
  for m,c in db.items():c.close()
  source.close()
print('sqlite',sqlite3.sqlite_version,'seed',seed,'all exact')
