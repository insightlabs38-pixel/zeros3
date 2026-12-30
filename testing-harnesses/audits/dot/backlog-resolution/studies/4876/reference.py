import pathlib,sys,json,struct,csv,hashlib,collections
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4875/out/source.json'))
for f in m['files']:assert sha((root/f['file']).read_bytes())==f['sourceSHA']
counts=collections.Counter()
def vector(p,kind):
 if kind in ('f32','f16'):
  dim,res=struct.unpack_from('<HH',p);width=4 if kind=='f32' else 2;assert dim>0 and res==0 and len(p)==4+dim*width;vals=[p[i:i+width] for i in range(4,len(p),width)];counts[kind]+=1;counts[kind+'Values']+=dim;counts[kind+'Nonzero']+=sum(int.from_bytes(x,'little')&((1<<(width*8-1))-1)!=0 for x in vals)
  return struct.pack('>HH',dim,res)+b''.join(x[::-1] for x in vals)
 dim,nnz,res=struct.unpack_from('<III',p);assert dim>0 and res==0 and len(p)==12+nnz*8;indices=struct.unpack_from('<'+'I'*nnz,p,12);assert all(i<dim for i in indices) and list(indices)==sorted(set(indices));v=[p[i:i+4] for i in range(12+nnz*4,len(p),4)];counts['sparse']+=1;counts['sparseNNZ']+=nnz;counts['maxSparseDim']=max(counts['maxSparseDim'],dim)
 return struct.pack('>III',dim,nnz,res)+struct.pack('>'+'I'*nnz,*indices)+b''.join(x[::-1] for x in v)
p=(root/'heap.bin').read_bytes();data={}
for b in range(len(p)//8192):
 page=p[b*8192:(b+1)*8192];h=header(page,b)
 if not h:continue
 for x in items(page,h):
  if x['lp_flags']!=1:continue
  th,q,n=tuplehead(page,x['lp_off'],x['lp_len']);assert n==4;at=th['t_hoff'];v=[q[at:at+4][::-1].hex()];at+=4
  for j,kind in enumerate(('f32','f16','sparse'),1):
   if th['t_bits'] and th['t_bits'][j]=='0':v.append('-');counts['null']+=1;continue
   if q[at]&1:z=q[at]>>1;raw=q[at+1:at+z];at+=z
   else:at=(at+3)//4*4;z=struct.unpack_from('<I',q,at)[0];assert z&3==0;z>>=2;raw=q[at+4:at+z];at+=z
   v.append(vector(raw,kind).hex())
  assert at==len(q);data[f"({b},{x['lp']})"]=v
rows=list(csv.reader(open(root/'oracle.csv')))[1:];hash=hashlib.sha256()
for r in rows:
 assert data[r[0]]==r[1:],(r[0],r[1:2],data[r[0]][:1])
 for v in r[2:]:
  if v=='-':hash.update(b'\0')
  else:b=bytes.fromhex(v);hash.update(b'\1'+struct.pack('<I',len(b))+b)
print(json.dumps(dict(sourceSHA=sha(p),sourceBytes=len(p),rows=len(rows),counts=dict(counts),digest=hash.hexdigest()),separators=(',',':')))
