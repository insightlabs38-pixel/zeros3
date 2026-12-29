import pathlib,sys,struct,json,zlib,hashlib
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]))
sha=lambda b:hashlib.sha256(b).hexdigest()
def plane(b):return b''.join(b[i::8]for i in range(8))
def unplane(b):
 n=len(b)//8;o=bytearray(len(b))
 for i in range(8):o[i::8]=b[i*n:(i+1)*n]
 return bytes(o)
rows=[];past={}
for x in pins:
 f=(base/f"{x['seed']}-{x['cut']}"/'state.safetensors').read_bytes();assert sha(f)==x['sha256']
 n=struct.unpack_from('<Q',f)[0]+8;body=f[n:];words=len(body)//8;cuts=[(words*i//4)*8 for i in range(5)]
 for s in range(4):
  cur=body[cuts[s]:cuts[s+1]];p=plane(cur);assert unplane(p)==cur
  fs=[len(zlib.compress(cur,3)),len(zlib.compress(p,3))]
  last=past.get((x['seed'],s));ds=None
  if last is not None:
   d=bytes(a^b for a,b in zip(cur,last));z=plane(d);assert bytes(a^b for a,b in zip(unplane(z),last))==cur
   ds=[len(zlib.compress(d,3)),len(zlib.compress(z,3))]
  rows.append(dict(seed=x['seed'],cut=x['cut'],shard=s,full=fs,delta=ds))
  past[x['seed'],s]=cur
print(json.dumps(rows,separators=(',',':'),sort_keys=True))
