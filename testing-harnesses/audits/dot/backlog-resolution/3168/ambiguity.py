import pathlib,sys,struct,hashlib,json,fractions,random,collections,numpy as np
s=pathlib.Path('studies/3167/replay.py').read_text();exec(s[s.index('def U('):s.index('rows=[]')]);rng=random.Random(2353168)
counts=collections.Counter();hist=collections.Counter();examples=[]
for w in (4,8):
 limb=w*8;lo=-(1<<(limb-1));hi=(1<<(limb-1))-1;maxe=10 if w==4 else 18
 for i in range(256):
  n=rng.randrange(1,65);e=rng.randrange(maxe+1);f=rng.randrange(e+1);frame=rng.choice([lo,lo+1000,-10000,0,hi-1000,rng.randint(lo,hi)]);bw=rng.randrange(limb+1);mask=(1<<bw)-1
  span=min(hi-frame,mask);codes=[frame+rng.randint(0,span) for _ in range(n)];codes[0]=frame
  ex=rng.sample(range(n),rng.randrange(min(n,7)+1));raw=[]
  for j,c in enumerate(codes):
   if j in ex:raw.append(rng.getrandbits(limb).to_bytes(w,'little'));continue
   if w==4:v=np.float32(np.float32(np.float32(c)*np.float32('1e'+str(f)))*np.float32('1e-'+str(e)));raw.append(struct.pack('<f',v))
   else:v=(float(c)*float('1e'+str(f)))*float('1e-'+str(e));raw.append(struct.pack('<d',v))
   d=c-guess(b''.join(raw[-1:]),w,0,e,f,frame,mask);hist[str(w)]+=int(d!=0)
   if d and len(examples)<12:examples.append(dict(width=w,code=c,guess=c-d,correction=d,e=e,f=f,frame=frame,bw=bw))
  packed=sum((c-frame)<<(j*bw) for j,c in enumerate(codes)).to_bytes((n*bw+7)//8,'little')
  # Single vector log6; deliberately arbitrary but normative frame and
  # exceptions. ALP's encoder need not choose a minimal frame/width.
  p=b'\x00\x00\x06'+struct.pack('<iI',n,4)+struct.pack('<BBH',e,f,len(ex))+frame.to_bytes(w,'little',signed=True)+bytes([bw])+packed+struct.pack('<'+'H'*len(ex),*ex)+b''.join(raw[j] for j in ex)
  recipe,c=encode(p,b''.join(raw),w);r=replay(recipe,b''.join(raw),w);assert r==p
  counts['vectors']+=1;counts['nonnull']+=n;counts['exceptions']+=len(ex);counts['corrections']+=c;counts['vectors_needing_correction']+=int(c>0);counts['original_bytes']+=len(p);counts['recipe_bytes']+=len(recipe)
assert counts['corrections']>0
print(json.dumps(dict(counts=counts,corrections_by_width=hist,examples=examples,note='Synthetic normative diversity control, not actual external producer or native storage claim.'),indent=2))
