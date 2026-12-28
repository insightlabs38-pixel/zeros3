import pathlib,sys,struct,hashlib,json,fractions,collections,pyarrow.parquet as pq,numpy as np
root=pathlib.Path(sys.argv[1]);f=pq.ParquetFile(root/'alp_extended.zstd.parquet');xs=json.load(open('studies/3159/out/result.json'))
def U(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def Z(x):return 2*x if x>=0 else -2*x-1
def get(b,p):
 n=0
 for i in range(10):
  q=b[p];p+=1;n|=(q&127)<<(i*7)
  if q<128:return n,p
 raise ValueError('varint')
def unz(x):return -(x//2)-1 if x&1 else x//2
def guess(raw,w,j,e,f,frame,mask):
 v=struct.unpack_from('<f' if w==4 else '<d',raw,j*w)[0]
 return max(frame,min(frame+mask,round(fractions.Fraction.from_float(v)*10**(e-f))))
def encode(p,raw,w):
 log=p[2];n=struct.unpack_from('<i',p,3)[0];vs=1<<log;cnt=(n+vs-1)//vs;off=struct.unpack_from('<'+'I'*cnt,p,7);out=bytearray(p[:7]);counts=0
 for i,a in enumerate(off):
  q=p[7+a:7+off[i+1] if i+1<cnt else len(p)];sz=min(vs,n-i*vs);r=raw[i*vs*w:(i*vs+sz)*w];e,f,ne=struct.unpack_from('<BBH',q);frame=int.from_bytes(q[4:4+w],'little',signed=True);bw=q[4+w];mask=(1<<bw)-1;l=(sz*bw+7)//8;packed=int.from_bytes(q[5+w:5+w+l],'little');ex=list(struct.unpack_from('<'+'H'*ne,q,5+w+l));seen=set(ex);co=[]
  out+=q[:5+w]+q[5+w+l:5+w+l+2*ne]
  for j in ex:
   d=(packed>>(j*bw))&mask if bw else 0;out+=U(d)
  for j in range(sz):
   if j in seen:continue
   d=frame+((packed>>(j*bw))&mask if bw else 0)-guess(r,w,j,e,f,frame,mask)
   if d:co.append((j,d))
  out+=U(len(co));counts+=len(co)
  for j,d in co:out+=U(j)+U(Z(d))
 return bytes(out),counts
def replay(recipe,raw,w):
 log=recipe[2];n=struct.unpack_from('<i',recipe,3)[0];vs=1<<log;cnt=(n+vs-1)//vs;at=7;body=bytearray();offs=[]
 for i in range(cnt):
  offs.append(4*cnt+len(body));sz=min(vs,n-i*vs);r=raw[i*vs*w:(i*vs+sz)*w];header=recipe[at:at+5+w];at+=5+w;e,f,ne=struct.unpack_from('<BBH',header);frame=int.from_bytes(header[4:4+w],'little',signed=True);bw=header[4+w];mask=(1<<bw)-1
  pos=recipe[at:at+2*ne];at+=2*ne;ex=list(struct.unpack('<'+'H'*ne,pos));deltas=[None]*sz
  for j in ex:deltas[j],at=get(recipe,at)
  for j in range(sz):
   if deltas[j] is None:deltas[j]=guess(r,w,j,e,f,frame,mask)-frame
  nc,at=get(recipe,at)
  for _ in range(nc):
   j,at=get(recipe,at);d,at=get(recipe,at);deltas[j]+=unz(d)
  assert all(0<=x<=mask for x in deltas)
  packed=sum(x<<(j*bw) for j,x in enumerate(deltas)).to_bytes((sz*bw+7)//8,'little')
  body+=header+packed+pos+b''.join(r[j*w:(j+1)*w] for j in ex)
 assert at==len(recipe)
 return recipe[:7]+struct.pack('<'+'I'*cnt,*offs)+body
rows=[]
for x in xs:
 w=x['width'];p=(root/'pages'/x['file']).read_bytes();a=f.read_row_group(x['group'],columns=['float_plain' if w==4 else 'double_plain']).column(0).combine_chunks();valid=a.is_valid().to_numpy(zero_copy_only=False)
 raw=np.frombuffer(a.buffers()[1],dtype='<u4' if w==4 else '<u8',count=len(a))[valid].tobytes()
 assert hashlib.sha256(raw).hexdigest()==x['decoded_sha']
 recipe,corrections=encode(p,raw,w);restored=replay(recipe,raw,w);assert restored==p
 rows.append(dict(group=x['group'],column=x['column'],width=w,value_bytes=len(raw),recipe_bytes=len(recipe),original_ALP_bytes=len(p),corrected=corrections,restored_sha=hashlib.sha256(restored).hexdigest(),recipe_sha=hashlib.sha256(recipe).hexdigest()))
print(json.dumps(dict(pages=len(rows),recipe_bytes=sum(z['recipe_bytes'] for z in rows),original_ALP_bytes=sum(z['original_ALP_bytes'] for z in rows),raw_semantic_bytes=sum(z['value_bytes'] for z in rows),corrections=sum(z['corrected'] for z in rows),rows=rows),indent=2))
