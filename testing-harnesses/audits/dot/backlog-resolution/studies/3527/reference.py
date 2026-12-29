import pathlib,sys,os,hashlib,struct,json,time,errno
base=pathlib.Path(sys.argv[1]);ref=json.load(open(pathlib.Path(__file__).parent.parent/'3499/out/result.json'))
sources={'sparse':base/'zs-erofs3448/sparse3472/source/sparse.bin','dense-copy':base/'zs-composefs3503/objects/b6/58077dffa6cd833dc9dab1f96e5c62b8ff236be7668270bcb72487eca23b7c','go':pathlib.Path('/tmp/zs-base235/zeros3.go')}
def spans(fd,size,B):
 out=[];at=0
 while at<size:
  try:lo=os.lseek(fd,at,os.SEEK_DATA)
  except OSError as e:
   if e.errno==errno.ENXIO:break
   raise
  hi=min(size,os.lseek(fd,lo,os.SEEK_HOLE));a,b=lo//B,(hi+B-1)//B
  if out and a<=out[-1][1]:out[-1]=(out[-1][0],max(out[-1][1],b))
  else:out.append((a,b))
  at=hi
 return out
def run(p,alg,salt,skip):
 B=4096;D=32 if alg=='sha256' else 64;pad=salt.ljust(64 if D==32 else 128,b'\0') if salt else b'';H=lambda b:hashlib.new(alg,pad+b).digest()
 st=p.stat();n=st.st_size;fd=os.open(p,os.O_RDONLY);read=0;reuse=0;flat=hashlib.sha256();leaf=[];zero=bytes(B);zd=H(zero);start=time.perf_counter_ns()
 try:
  ranges=spans(fd,n,B)if skip else [(0,(n+B-1)//B)];j=0
  for i in range((n+B-1)//B):
   k=min(B,n-i*B)
   while j<len(ranges)and i>=ranges[j][1]:j+=1
   if j<len(ranges)and ranges[j][0]<=i:
    b=os.pread(fd,k,i*B);assert len(b)==k;read+=k;flat.update(b);leaf.append(H(b.ljust(B,b'\0')))
   else:
    flat.update(zero[:k]);leaf.append(zd);reuse+=1
  levels=[]
  while len(leaf)>1:
   blocks=[b''.join(leaf[i:i+B//D]).ljust(B,b'\0')for i in range(0,len(leaf),B//D)];levels.append(blocks);leaf=[H(b)for b in blocks]
  root=leaf[0]if leaf else bytes(D);desc=bytearray(256);struct.pack_into('<BBBBIQ',desc,0,1,1 if D==32 else 2,12,len(salt),0,n);desc[16:16+D]=root;desc[80:80+len(salt)]=salt
  return dict(flat=flat.hexdigest(),digest=hashlib.new(alg,desc).hexdigest(),tree=hashlib.sha256(b''.join(b for lv in reversed(levels)for b in lv)).hexdigest(),source_bytes=read,reused= reuse,wall_ns=time.perf_counter_ns()-start)
 finally:os.close(fd)
rows=[]
for name,p in sources.items():
 for alg in ['sha256','sha512']:
  for salt in [b'',bytes.fromhex('0123456789abcdef00112233445566778899aabbccddeeff1020304050607080')]:
   x=next(r for r in ref['rows']if r['name']==('go'if name=='go'else 'sparse')and r['algorithm']==alg and r['block']==4096 and r['salt']==salt.hex())
   pairs=[]
   for i in range(3):
    a,b=(run(p,alg,salt,False),run(p,alg,salt,True))if i%2==0 else (lambda b,a:(a,b))(run(p,alg,salt,True),run(p,alg,salt,False))
    for r in [a,b]:assert r['flat']==x['source_sha'] and r['digest']==x['digest'] and r['tree']==x['tree_sha']
    pairs.append(dict(stock=a,selected=b))
   rows.append(dict(source=name,algorithm=alg,salt=bool(salt),size=p.stat().st_size,allocated=p.stat().st_blocks*512,pairs=pairs))
print(json.dumps(rows,indent=2))
