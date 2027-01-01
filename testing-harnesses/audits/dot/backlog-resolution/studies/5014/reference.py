"""Independent randomized differential stress of 5013 coalesced ordered radix model."""
import pathlib,sys,random,hashlib,json
source=pathlib.Path(sys.argv[1]).read_text()
core=source[:source.index('allrows=[]')]
ns={'__name__':'ordered_radix_model','__file__':sys.argv[1]}
# Core contains only independently reviewed model definitions, with no fixture invocation.
save=sys.argv;sys.argv=['reference','.', '.'];core=core.replace("root=pathlib.Path(sys.argv[1]);oracle={x['label']:x for x in map(json.loads,open(sys.argv[2])) if x.get('mode')=='radix'}","")
exec(compile(core,sys.argv[1],'exec'),ns);sys.argv=save
Trie=ns['Trie'];d=ns['sha']
def full(rows):
 t=Trie()
 if rows:t.build(rows)
 t.finish();return t
def verify(t,rows):
 want=full(rows)
 assert (t.root.digest if t.root else None)==(want.root.digest if want.root else None)
 actual=t.full_reach();other=want.full_reach();assert {k:n.wire for k,n in actual.items()}=={k:n.wire for k,n in other.items()}
 assert {n.key:n.val for n in actual.values() if n.key is not None}=={k:d(v) for k,v in rows.items()}
 return len(actual)
def key(r,mode):
 if mode==0:b=bytes(r.randrange(1,256) for _ in range(r.randrange(1,32)))
 elif mode==1:b=b'a'*r.randrange(1,20)+bytes([r.randrange(1,256)])
 elif mode==2:b=b'go/src/compiler/' + bytes(r.randrange(1,256) for _ in range(r.randrange(1,8)))
 else:b=bytes([r.randrange(1,20)])+b'k'*r.randrange(1,20)+bytes([r.randrange(1,20)])
 return b+b'\0'
count=0;checks=0;max_nodes=0;nonempty=0
for seed in range(32):
 r=random.Random(seed*7919+77);keys=sorted({key(r,seed%4) for _ in range(160)});rows={};t=Trie();t2=Trie()
 for phase in range(48):
  if phase%12==11:ops=[(k,None) for k in rows] # full removal
  else:
   ks=r.sample(keys,r.randint(1,min(len(keys),48)))
   ops=[(k,None if r.random()<.38 else r.randbytes(r.randint(0,256))) for k in ks]
  # Unique sorted semantic batch, two distinct arrival orders, independent oracle.
  for k,v in ops:
   if v is None:rows.pop(k,None)
   else:rows[k]=v
  a=ops.copy();b=ops.copy();r.shuffle(a);r.shuffle(b)
  t.apply(a);t.finish();t2.apply(b);t2.finish()
  n=verify(t,rows);m=verify(t2,rows);assert n==m
  assert set(t.all)==set(t2.all)
  count+=1;checks+=2;max_nodes=max(max_nodes,n);nonempty+=bool(rows)
 print(json.dumps(dict(seed=seed,phase_count=48,keys=len(keys),exact=True),sort_keys=True))
print(json.dumps(dict(batches=count,full_differentials=checks,max_current_nodes=max_nodes,nonempty_batches=nonempty,empty_batches=count-nonempty,exact=True),sort_keys=True))
