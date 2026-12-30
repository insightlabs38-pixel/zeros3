import pathlib,hashlib,json,sys,collections
ZERO=bytes(32);WIDTH=16;DEPTH=4;BOTTOM=1<<(4*DEPTH);UPPER=sum(1<<(4*i)for i in range(DEPTH))*32

def sha(b):return hashlib.sha256(b).digest()
def vi(n):
 b=bytearray()
 while n>=128:b.append((n&127)|128);n>>=7
 b.append(n);return bytes(b)
def branch(level,kids):return sha(bytes((0x70,level))+b''.join(kids))if any(k!=ZERO for k in kids)else ZERO

def make(rows,boundary):
 leaves=collections.defaultdict(list)
 for key,value in rows:
  idx=int.from_bytes(sha(b'zeros3/projection/key/v1\x00'+boundary+key)[:2],'big');leaves[idx].append((key,value))
 values={i:sha(b'zeros3/projection/leaf/v1\x00'+b''.join(vi(len(k))+k+v for k,v in sorted(a)))for i,a in leaves.items()}
 # Independent dense array and sparse occupied-only reducers, compare every node at every level.
 dense=[ZERO]*BOTTOM
 for i,v in values.items():dense[i]=v
 levels=[len(values)];exact=0
 for level in reversed(range(DEPTH)):
  parents={i//WIDTH for i in values};sparse={p:branch(level,[values.get(p*WIDTH+j,ZERO)for j in range(WIDTH)])for p in parents}
  dense=[branch(level,dense[j:j+WIDTH])for j in range(0,len(dense),WIDTH)]
  assert all(v==sparse.get(i,ZERO)for i,v in enumerate(dense));exact+=len(dense);values=sparse;levels.append(len(values))
 return dense[0],levels,exact

def main(root):
 root=pathlib.Path(root);rows=[];manifest=hashlib.sha256()
 for p in sorted(root.rglob('*')):
  if not p.is_file()or p.suffix not in('.go','.s'):continue
  k=p.relative_to(root).as_posix().encode();v=sha(p.read_bytes());rows.append((k,v));manifest.update(vi(len(k))+k+v)
 assert rows;result=[]
 # Real source inventory and actual prefix populations; shrink/regrowth sequence is controlled, not an observed production trace.
 cohorts=[('all',rows),('cmd',[r for r in rows if r[0].startswith(b'cmd/')]),('runtime',[r for r in rows if r[0].startswith(b'runtime/')]),('net',[r for r in rows if r[0].startswith(b'net/')]),('crypto',[r for r in rows if r[0].startswith(b'crypto/')]),('archive',[r for r in rows if r[0].startswith(b'archive/')])]
 cohorts += [('controlled-retain-'+str(n),rows[:n])for n in (4096,1024,128,16,0,128,4096)]
 boundary=sha(b'dots-local-projection-occupancy-v1')
 for name,part in cohorts:
  rootHash,l,exact=make(part,boundary);occupied=l[0];parentPages=l[1]
  result.append({'cohort':name,'rows':len(part),'root':rootHash.hex(),'occupiedLeaves':occupied,'occupiedParents':parentPages,'allLevelOccupied':l,'denseDigestBytes':(BOTTOM*32)+UPPER,'pagedDigestBytes':parentPages*WIDTH*32+UPPER,'sparseDigestKeyLowerBound':occupied*40+UPPER,'exactAncestorDigestComparisons':exact})
 print(json.dumps({'manifest':manifest.hexdigest(),'totalRows':len(rows),'cases':result,'note':'packed-key/digest and page payload only; Go map/allocator overhead and wall not measured'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
