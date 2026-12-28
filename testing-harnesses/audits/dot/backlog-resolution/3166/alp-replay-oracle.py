import pathlib,sys,struct,json,hashlib,math,collections,fractions,numpy as np
root=pathlib.Path(sys.argv[1]);manifest=json.load(open('studies/3159/out/result.json'))
counts=collections.Counter();hist=collections.Counter();examples=[];wire=0
def roundrat(x):return round(x)
def zz(x):return 2*x if x>=0 else -2*x-1
def uv(x):
 b=bytearray()
 while x>=128:b.append(128|(x&127));x>>=7
 b.append(x);return bytes(b)
for x in manifest:
 p=(root/x['file']).read_bytes();w=x['width'];vs=1<<p[2];n=x['nonnull'];cnt=(n+vs-1)//vs;offs=list(struct.unpack_from('<'+'I'*cnt,p,7));out=bytearray(p[:7+4*cnt]);wire+=len(p)
 for i,off in enumerate(offs):
  a=7+off;z=7+offs[i+1] if i+1<cnt else len(p);q=p[a:z];sz=min(vs,n-i*vs);e,f,ne=struct.unpack_from('<BBH',q);frame=int.from_bytes(q[4:4+w],'little',signed=True);bw=q[4+w];l=(sz*bw+7)//8
  packed=int.from_bytes(q[5+w:5+w+l],'little');mask=(1<<bw)-1;codes=[frame+((packed>>(j*bw))&mask if bw else 0) for j in range(sz)]
  ex=list(struct.unpack_from('<'+'H'*ne,q,5+w+l)) if ne else [];rawex=q[5+w+l+2*ne:];exset=set(ex)
  # Do not derive exceptional placeholder integers from exception float bits.
  # Nonexception inverse uses exact rational represented floating point and
  # ideal integer decimal rescaling; a correction is independent replay recipe.
  guessed=[];corrections=[];placeholder=[]
  for j,code in enumerate(codes):
   if j in exset:
    g=frame;placeholder.append(code-frame);counts['exception']+=1;counts['placeholder_equal_frame']+=int(code==frame)
   else:
    if w==4:v=float(np.float32(np.float32(np.float32(code)*np.float32('1e'+str(f)))*np.float32('1e-'+str(e))))
    else:v=(float(code)*float('1e'+str(f)))*float('1e-'+str(e))
    if not math.isfinite(v):raise ValueError('unexpected nonfinite non-exception')
    g=roundrat(fractions.Fraction.from_float(v)*10**(e-f));g=max(frame,min(frame+mask,g))
    d=code-g;counts['ordinary']+=1;counts['ordinary_exact']+=int(d==0);hist[str(d)]+=1
    if d:corrections.append((j,d))
   guessed.append(g)
  # Replay from recovered guesses plus explicitly preserved exception and
  # nonexception corrections (positions and original exceptional value bits).
  for j,d in zip(ex,[]):pass
  for j in ex:guessed[j]=codes[j]
  for j,d in corrections:guessed[j]+=d
  assert guessed==codes
  regenerated=sum((g-frame)<<(j*bw) for j,g in enumerate(guessed)).to_bytes(l,'little')
  assert regenerated==q[5+w:5+w+l]
  out.extend(q[:5+w]+regenerated+q[5+w+l:])
  counts['vectors']+=1;counts['vectors_no_ordinary_correction']+=int(not corrections);counts['correction_bytes']+=sum(len(uv(j))+len(uv(zz(d))) for j,d in corrections);counts['placeholder_bytes']+=sum(len(uv(d)) for d in placeholder);counts['packed_original_bytes']+=l;counts['vector_meta_exception_bytes']+=len(q)-l
  if corrections and len(examples)<12:examples.append(dict(group=x['group'],column=x['column'],vector=i,width=w,e=e,f=f,bw=bw,frame=frame,corrections=corrections[:6]))
 assert out==p,(x['file'],hashlib.sha256(out).hexdigest())
print(json.dumps(dict(pages=len(manifest),wire_bytes=wire,counts=counts,correction_hist=hist,examples=examples,note='Recipe cost excludes common semantic value representation, per-vector correction count coding and offsets, not native storage savings.'),indent=2))
