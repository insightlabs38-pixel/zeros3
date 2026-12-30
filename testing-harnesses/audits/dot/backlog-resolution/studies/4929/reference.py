import pathlib,sys,json,struct,csv,hashlib,bisect,random
csv.field_size_limit(512*1024);root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for a in json.load(open('studies/4928/out/reference.json')):
 rows={int(x['k']):bytes.fromhex(x['wire']) for x in csv.DictReader(open(root/a['stage']/'oracle.csv'))};b=rows[a['key']];dim,n,res=struct.unpack_from('>III',b);idx=struct.unpack_from('>'+str(n)+'I',b,12);vals=struct.unpack_from('>'+str(n)+'I',b,12+4*n)
 rng=random.Random(a['key']*17+sum(map(ord,a['stage'])))
 intervals=[(0,0),(0,dim),(0,1),(idx[0],idx[0]+1),(idx[-1],idx[-1]+1),(idx[0]+1,idx[1]),(idx[n//2]-1,idx[n//2]+1),(idx[n//2],idx[min(n-1,n//2+23)]+1),(dim-1,dim)]
 for _ in range(16):
  mid=idx[rng.randrange(n)];delta=rng.choice([1,4,64,256,max(1,dim//10)]);intervals.append((max(0,mid-delta),min(dim,mid+delta+1)))
 for _ in range(8):
  low=rng.randrange(dim);high=min(dim,low+rng.choice([1,5,32,256]));intervals.append((low,high))
 q=[]
 for lo,hi in intervals:
  i,j=bisect.bisect_left(idx,lo),bisect.bisect_left(idx,hi);raw=b''.join(struct.pack('<II',idx[k],vals[k]) for k in range(i,j));q.append(dict(lo=lo,hi=hi,count=j-i,sha=sha(raw)))
 out.append({k:v for k,v in a.items() if k!='ranges'}|dict(queries=q))
print(json.dumps(out,separators=(',',':')))
