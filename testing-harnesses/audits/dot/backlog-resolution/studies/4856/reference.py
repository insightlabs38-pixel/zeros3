import pathlib,sys,json,struct,csv,hashlib,collections
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4855/out/source.json'))
for f in m['files']:assert sha((root/f['file']).read_bytes())==f['sourceSHA']
fmt=['q','i','h','B','I','Q','16s','i','q','q','q',None,None]
p=(root/'heap.bin').read_bytes();data={}
for b in range(len(p)//8192):
 page=p[b*8192:(b+1)*8192];h=header(page,b)
 if not h:continue
 for x in items(page,h):
  if x['lp_flags']!=1:continue
  th,q,n=tuplehead(page,x['lp_off'],x['lp_len']);assert n==len(fmt);null=th['t_bits'];at=th['t_hoff'];values=[]
  for i,f in enumerate(fmt):
   if null and null[i]=='0':values.append('-');continue
   if f:
    size=struct.calcsize('<'+f);align=1 if f=='16s' else size;at=(at+align-1)//align*align;v=struct.unpack_from('<'+f,q,at)[0];at+=size;values.append(struct.pack('>'+f,v).hex())
   else:
    if q[at]&1:n=q[at]>>1;assert n>=1;v=q[at+1:at+n];at+=n
    else:at=(at+3)//4*4;n=struct.unpack_from('<I',q,at)[0];assert n&3==0;n>>=2;v=q[at+4:at+n];at+=n
    values.append(v.hex())
  assert at==len(q);data[f"({b},{x['lp']})"]=values
rows=list(csv.reader(open(root/'oracle.csv')))[1:];h=hashlib.sha256();nulls=empties=0
for r in rows:
 values=data[r[0]];assert values==r[1:],(r,values)
 for v in values:
  if v=='-':h.update(b'\0');nulls+=1;continue
  b=bytes.fromhex(v);empties+=not b;h.update(b'\1'+struct.pack('<I',len(b))+b)
print(json.dumps(dict(sourceSHA=sha(p),sourceBytes=len(p),rows=len(rows),fields=len(rows)*len(fmt),nulls=nulls,empties=empties,digest=h.hexdigest()),separators=(',',':')))
