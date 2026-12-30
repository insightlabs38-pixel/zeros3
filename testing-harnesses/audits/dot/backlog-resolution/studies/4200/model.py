import pathlib,sys,json,gzip,hashlib,random,math,bisect,collections
root=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4196/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def hashpair(k):
 a=hashlib.blake2b(k,digest_size=16).digest();return int.from_bytes(a[:8],'little'),int.from_bytes(a[8:],'little')|1
res=[]
for f in mf:
 d=long if f['name'].startswith(('chicken-','insect-')) else root;p=(d/f['name']).read_bytes();assert sha(p)==f['wireSHA'];raw=gzip.decompress(p) if f['name'].endswith('.gz') else p;assert sha(raw)==f['rawSHA']
 lines=raw.splitlines(keepends=True);i=0;s=set()
 while i<len(lines):
  h=lines[i].rstrip(b'\r\n');i+=1;assert h.startswith(b'@');s.add(h[1:]);n=0
  while not lines[i].startswith(b'+'):n+=len(lines[i].rstrip(b'\r\n'));i+=1
  i+=1;m=0;ql=0
  while m<n or ql==0:m+=len(lines[i].rstrip(b'\r\n'));i+=1;ql+=1
  assert m==n
 keys=sorted(s);rnd=random.Random(4200);negative=[]
 for j in range(4096):
  k=keys[rnd.randrange(len(keys))]+b' ~absent'+str(j).encode()
  assert k not in s;negative.append(k)
 # Near-key probes, within known lexicographic key span. Exact directory
 # range naturally eliminates those beyond the last real key.
 within=[k for k in negative if keys[0]<k<keys[-1]]
 pairs=[hashpair(k) for k in keys];probes=[hashpair(k) for k in within];arms=[]
 for bpk in (8,10,12):
  m=max(64,math.ceil(len(keys)*bpk/8)*8);k=max(1,round(bpk*math.log(2)));bits=bytearray(m//8)
  for a,b in pairs:
   for j in range(k):v=(a+j*b)%m;bits[v//8]|=1<<(v%8)
  def has(a,b):return all(bits[(v:=(a+j*b)%m)//8]&(1<<(v%8)) for j in range(k))
  assert all(has(a,b) for a,b in pairs)
  fp=sum(has(a,b) for a,b in probes)
  arms.append(dict(bitsPerKey=bpk,bytes=len(bits),hashes=k,positive=len(keys),nearNegative=len(within),falsePositive=fp,avoided=len(within)-fp))
 res.append(dict(file=f['name'],unique=len(keys),allNearNegative=len(negative),outOfRange=len(negative)-len(within),arms=arms))
print(json.dumps(res,indent=2))
