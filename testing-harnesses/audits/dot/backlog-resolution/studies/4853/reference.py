import pathlib,sys,json,csv,struct,hashlib
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];decode=g['decode'];root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4792/out/source.json')):
 d=root/a['stage'];p=(d/'heap.bin').read_bytes();source=next(x for x in a['files'] if x['file']=='heap.bin');assert hashlib.sha256(p).hexdigest()==source['sourceSHA'];physical={}
 for b in range(len(p)//8192):
  page=p[b*8192:(b+1)*8192];h=header(page,b)
  if not h:continue
  for x in items(page,h):
   if x['lp_flags']!=1:continue
   th,q,attrs=tuplehead(page,x['lp_off'],x['lp_len']);physical[f"({b},{x['lp']})"]=decode(q,attrs,th)
 oracle=list(csv.DictReader(open(d/'visible.csv')));hash=hashlib.sha256()
 for row in oracle:
  expected=[int(row['k']),int(row['grp']),int(row['s']) if row['s'] else None,row['b']=='t' if row['b'] else None,row['label'] if row['label'] else None];assert physical[row['ctid']]==expected
  enc=bytearray()
  for i,v in enumerate(expected):
   enc+=bytes((0,)) if v is None else bytes((1,))+ (struct.pack('<q',v) if i<3 else bytes((int(v),)) if i==3 else struct.pack('<I',len(v.encode()))+v.encode())
  hash.update(enc)
 out.append(dict(stage=a['stage'],sourceSHA=source['sourceSHA'],sourceBytes=len(p),visible=len(oracle),physical=len(physical),digest=hash.hexdigest()))
print(json.dumps(out,separators=(',',':')))
