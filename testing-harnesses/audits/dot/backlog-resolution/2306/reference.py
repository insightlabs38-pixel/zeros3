"""Exact bounded-dependency reference inspired by Everett. Not a trained video model."""
import numpy as np,tarfile,hashlib,sys,json,time
from functools import lru_cache
from pathlib import Path
sha=lambda p:hashlib.sha256(p).hexdigest()
p=Path(sys.argv[1]);assert sha(p.read_bytes())=='df5907f88abf25ea8a4ead853266f8405b27f43e64bc306be32dc5531d1e7a93'
with tarfile.open(p) as t:
 raw=t.extractfile('siftsmall_base.fvecs').read()
 assert sha(raw)=='1e90414a3254361aba48a0d58e461f7661fb135dabb3da985290e94de8f60fe0'
 x=np.frombuffer(raw,dtype='<u4').reshape(-1,129)[:,1:].copy().view('<f4')[:,:32]/np.float32(255)
D,L,W=32,8,4
rng=np.random.default_rng(20261225)
weights=[tuple((rng.standard_normal((D,D),dtype=np.float32)*np.float32(.1)).astype('<f4') for j in range(4)) for i in range(L)]
weight_sha=sha(b''.join(a.tobytes() for row in weights for a in row))
parents=[];anchors=[];depths=[];allh=[];kv=[]
def history(node):
 out=[]
 while node>=0 and len(out)<W:
  out.append(node);node=parents[node]
 return out[::-1]
def step(l,current,lower):
 q,k,v,o=weights[l]
 # Fixed per-cell arithmetic and traversal order, not batched different shapes.
 Q=np.dot(current,q);K=np.stack([np.dot(a,k) for a in lower]);V=np.stack([np.dot(a,v) for a in lower])
 score=np.dot(K,Q)*np.float32(1/np.sqrt(D));ex=np.exp(score-np.max(score));a=ex/np.sum(ex)
 return np.tanh(current+np.dot(np.dot(a,V),o)).astype('<f4')
def add(parent,a):
 node=len(parents);parents.append(parent);anchors.append(a.copy());depths.append(0 if parent<0 else depths[parent]+1)
 hs=[a.copy()];ks=[]
 for l in range(L):
  lower=[hs[l] if j==node else allh[j][l] for j in history(node)]
  _,k,v,_=weights[l];ks.append((np.dot(hs[l],k),np.dot(hs[l],v)))
  hs.append(step(l,hs[l],lower))
 allh.append(hs);kv.append(ks);return node
node=-1
for i in range(1024):node=add(node,x[i])
targets=[31,63,127,255,511,767,1023]
for i,t in enumerate(targets):
 for branch in range(2):
  node=t
  for j in range(12):node=add(node,x[1024+i*24+branch*12+j])
# include exact branch ends and random retained internal points
targets+=list(range(1035,len(parents),12))+[100,500,900]
def baseline(node):
 return b''.join(a.tobytes() for l in range(L) for j in history(node) for a in kv[j][l])
def restore(node,stride,anchor_pool,cache_pool):
 cells=set();reads=set()
 @lru_cache(None)
 def h(n,l):
  if l==0:
   reads.add((n,0));return anchor_pool[n]
  if stride and l%stride==0:
   reads.add((n,l));return cache_pool[(n,l)]
  prev=h(n,l-1);lower=[h(j,l-1) for j in history(n)]
  cells.add((n,l));return step(l-1,prev,lower)
 # reconstruct exact K/V for every layer and window position
 values=[]
 for l in range(L):
  _,k,v,_=weights[l]
  for j in history(node):
   z=h(j,l);values.extend([np.dot(z,k),np.dot(z,v)])
 return b''.join(a.tobytes() for a in values),len(cells),len(reads)
cache={(n,l):allh[n][l] for n in range(len(parents)) for l in range(1,L)}
pool=dict(enumerate(anchors))
print(json.dumps({'nodes':len(parents),'dimensions':D,'layers':L,'window':W,'weights_sha':weight_sha,'anchor_sha':sha(b''.join(v.tobytes() for v in anchors)),'anchor_bytes':len(parents)*D*4,'strong_per_chunk_KV_bytes':len(parents)*L*2*D*4,'naive_all_window_snapshots_bytes':sum(len(history(n))*L*2*D*4 for n in range(len(parents))),'targets':len(targets),'source':'SIFT10k first32 real float32 coordinates; deterministic untrained CPU local attention'}))
for stride in [0,2,4,8]:
 rows=[]
 for t in targets:
  start=time.monotonic_ns();b,c,r=restore(t,stride,pool,cache);wall=time.monotonic_ns()-start
  assert b==baseline(t),(stride,t,sha(b),sha(baseline(t)))
  rows.append({'depth':depths[t],'point':t,'cells_recomputed':c,'anchor_or_row_reads':r,'logical_read_bytes':r*D*4,'exact_window_sha':sha(b),'wall_ns':wall})
 print(json.dumps({'stride':stride,'stored_anchor_and_row_bytes':len(parents)*D*4*(1+((L-1)//stride if stride else 0)),'max_cells':max(r['cells_recomputed'] for r in rows),'max_logical_read_bytes':max(r['logical_read_bytes'] for r in rows),'rows':rows}))
# Retaining only ancestor closure of held points is a conservative lifetime
# policy; do not claim minimal floor or deletion from actual native engine.
held=[1023,1035,1095,1131];reachable=set()
for t in held:
 while t>=0 and t not in reachable:reachable.add(t);t=parents[t]
floor={n:pool[n] for n in reachable};cache2={k:v for k,v in cache.items() if k[0] in reachable}
for t in held:
 for stride in [0,2,4]:
  out,_,_=restore(t,stride,floor,cache2);assert out==baseline(t)
print(json.dumps({'held_points':held,'conservative_ancestor_floor_nodes':len(reachable),'released_branch_nodes':len(parents)-len(reachable),'held_exact':True}))
