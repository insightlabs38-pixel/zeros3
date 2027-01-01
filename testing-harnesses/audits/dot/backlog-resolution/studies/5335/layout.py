import pathlib,json,hashlib,collections,numpy as np,struct
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
X,Q,L=ns['sift'];c=ns['train'](L,256);qcd=np.stack([np.sum((c.astype(np.float64)-q)**2,axis=1) for q in Q]);choice=np.argsort(qcd,axis=1,kind='stable')
assert np.array_equal(X,X.astype(np.uint8)) and np.array_equal(L,L.astype(np.uint8))
rng=np.random.default_rng(5334);order=rng.permutation(len(X));gens=[X.copy()]
for j,n in enumerate((64,256,1024)):
 Y=gens[-1].copy();Y[order[:n]]=L[j*1024:j*1024+n];gens.append(Y)
def chunks(seq,cdc):
 if not cdc:return [seq[i:i+64] for i in range(0,len(seq),64)]
 done=[];begin=0
 for i,id in enumerate(seq):
  n=i-begin+1;roll=int.from_bytes(hashlib.sha256(struct.pack('<I',int(id))).digest()[:8],'little')
  if n>=128 or n>=16 and roll%49==0:done.append(seq[begin:i+1]);begin=i+1
 if begin<len(seq):done.append(seq[begin:])
 return done
reports=[]
for policy in ('input','global-cell','local-cell','local-keycut'):
 prev=set();history=set()
 for k,Y in enumerate(gens):
  assign=ns['ns']['assign'](Y,c);sequences=[np.arange(len(Y))] if policy=='input' else [np.argsort(assign,kind='stable')] if policy=='global-cell' else [np.flatnonzero(assign==i) for i in range(256)]
  allblocks=[];routes={};sizes={}
  raw=Y.astype(np.uint8);D=np.stack([np.sum((Y.astype(np.float64)-q)**2,axis=1) for q in Q])
  for seq in sequences:
   for ids in chunks(seq,policy=='local-keycut'):
    wire=struct.pack('<II',len(ids),raw.shape[1])+b''.join(struct.pack('<I',int(id))+raw[id].tobytes() for id in ids)
    digest=hashlib.sha256(wire).hexdigest();sizes[digest]=len(wire);allblocks.append(digest)
    for id in ids:
     id=int(id);assert id not in routes;routes[id]=digest
    records=np.frombuffer(wire[8:],dtype=np.uint8).reshape(len(ids),4+raw.shape[1])
    assert np.array_equal(np.frombuffer(records[:,:4].copy().tobytes(),dtype='<u4'),ids)
    assert np.array_equal(records[:,4:],raw[ids])
  assert len(routes)==len(X)
  cur=set(allblocks);r={'policy':policy,'gen':k,'root':hashlib.sha256(Y.tobytes()).hexdigest(),'blocks':len(cur),'total_bytes':sum(sizes.values()),'new_vs_prev':sum(sizes[x] for x in cur-prev),'new_vs_history':sum(sizes[x] for x in cur-history),'reused_blocks':len(cur&prev),'route_bytes':len(routes)*8,'queries':[]}
  for probes in (2,4,16):
   touched=0;payload=0;selected=0;recall=0
   for qi in range(len(Q)):
    ids=np.flatnonzero(np.isin(assign,choice[qi,:probes]));selected+=len(ids);bset={routes[int(id)] for id in ids};touched+=len(bset);payload+=sum(sizes[h] for h in bset)
    ref=np.argsort(D[qi],kind='stable')[:10];candidate=ids[np.argsort(D[qi,ids],kind='stable')[:10]]
    recall+=len(set(ref)&set(candidate))/10
   r['queries'].append({'probes':probes,'mean_used_blocks':touched/len(Q),'query_bytes':payload,'selected_rows':selected,'recall_at10':recall/len(Q)})
  prev=cur;history|=cur;reports.append(r);print(policy,k,r['new_vs_prev'],r['total_bytes'],[(q['probes'],q['query_bytes']) for q in r['queries']],flush=True)
(base/'5335/out/layout.json').write_text(json.dumps(reports,indent=2)+'\n')
