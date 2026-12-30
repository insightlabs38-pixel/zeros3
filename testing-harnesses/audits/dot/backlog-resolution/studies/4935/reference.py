import pathlib,sys,json,hashlib,struct,csv
csv.field_size_limit(512*1024);root=pathlib.Path(sys.argv[1]);pg=pathlib.Path(sys.argv[2]);pg2=pathlib.Path(sys.argv[3]);out=[]
def identity(name,rows,dim,w,source):
 posts={}
 for i,c,v in source:posts.setdefault(c,[]).append((i,v))
 h=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',dim,rows,w));n=0
 for c,items in sorted(posts.items()):
  for i,v in items:h.update(struct.pack('<QQQ',c,i,v));n+=1
 out.append(dict(name=name,rows=dim,dim=rows,width=w,entries=n,activeColumns=len(posts),sourceSHA=h.hexdigest()))
for x in json.load(open('studies/3358/out/source.json')):
 f=x['files'][0];p=(root/f['file']).read_bytes();assert hashlib.sha256(p).hexdigest()==f['sha'];rows,d,w=struct.unpack_from('<III',p)
 def triples():
  at=12
  for i in range(rows):
   k=struct.unpack_from('<I',p,at)[0];at+=4
   for _ in range(k):c=struct.unpack_from('<I',p,at)[0];at+=4;v=int.from_bytes(p[at:at+w],'little');at+=w;yield i,c,v
  assert at==len(p)
 identity(x['corpus']+'-'+x['mode'],rows,d,w,triples())
for base,names,prefix in [(pg,['kos','nips'],'pg-real-'),(pg2,['a','b','c'],'pg-mutation-')]:
 for name in names:
  rows=list(csv.DictReader(open(base/name/'oracle.csv')));dim=struct.unpack_from('>I',bytes.fromhex(rows[0]['wire']))[0]
  def triples():
   for i,x in enumerate(rows):
    b=bytes.fromhex(x['wire']);d,n,z=struct.unpack_from('>III',b);assert d==dim and z==0
    for j in range(n):yield i,struct.unpack_from('>I',b,12+j*4)[0],struct.unpack_from('>I',b,12+n*4+j*4)[0]
  identity(prefix+name,len(rows),dim,4,triples())
print(json.dumps(out,separators=(',',':')))
