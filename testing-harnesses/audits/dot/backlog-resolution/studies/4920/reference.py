import pathlib,sys,json,struct,csv,hashlib,collections
csv.field_size_limit(512*1024)
s=pathlib.Path('studies/4798/reference.py').read_text();g={};exec(s[:s.index('\nroot=')],g);scan=g['scan'];varlena=g['varlena'];sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4876/reference.py').read_text();g={};exec(s[s.index('counts=collections.Counter()'):s.index('\np=(root/\'heap.bin\')')],g|{'collections':collections,'struct':struct}) if False else None
root=pathlib.Path(sys.argv[1]);out=[]
def vector(p,typ):
 if typ in ('vector','halfvec'):
  dim,res=struct.unpack_from('<HH',p);w=4 if typ=='vector' else 2;assert res==0 and len(p)==4+dim*w;return struct.pack('>HH',dim,0)+b''.join(p[j:j+w][::-1] for j in range(4,len(p),w)),dim
 dim,n,res=struct.unpack_from('<III',p);assert res==0 and len(p)==12+8*n;return struct.pack('>III',dim,n,0)+b''.join(p[j:j+4][::-1] for j in range(12,len(p),4)),dim
for a in json.load(open('studies/4919/out/source.json')):
 typ='sparsevec';d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 base=(d/'base.bin').read_bytes();toast=(d/'toast.bin').read_bytes();oid=int(next(x['oid'] for x in csv.DictReader(open(d/'paths.csv')) if x['n']=='toast'));chunks=collections.defaultdict(dict);tuples={}
 for b,lp,h,q,n,off in scan(base):tuples[f"({b},{lp})"]=(h,q)
 for b,lp,h,q,n,off in scan(toast):
  at=h['t_hoff'];vid,seq=struct.unpack_from('<Ii',q,at);v,_=varlena(q,at+8);assert seq not in chunks[vid];chunks[vid][seq]=v
 rows=[]
 for x in csv.DictReader(open(d/'oracle.csv')):
  h,q=tuples[x['ctid']];at=h['t_hoff'];key=struct.unpack_from('<q',q,at)[0];assert key==int(x['k']);at+=8
  if x['wire']=='-':rows.append(dict(ctid=x['ctid'],key=key,null=True));continue
  if q[at:at+2]==b'\x01\x12':
   raw,ext,vid,rel=struct.unpack_from('<IIII',q,at+2);assert raw-4==ext and rel==oid;seq=chunks[vid];assert sorted(seq)==list(range(len(seq)));v=b''.join(seq[i] for i in range(len(seq)));assert len(v)==ext;mode='external-plain';assert int(x['size'])==ext
  else:
   v,_=varlena(q,at);mode='inline'
  wire,dim=vector(v,typ);assert wire==bytes.fromhex(x['wire']);rows.append(dict(ctid=x['ctid'],key=key,mode=mode,rawSHA=sha(v),rawBytes=len(v),wireSHA=sha(wire),wireBytes=len(wire),dimension=dim))
 out.append(dict(kind=a['stage'],baseSHA=sha(base),toastSHA=sha(toast),toastOID=oid,rows=rows))
print(json.dumps(out,separators=(',',':')))
