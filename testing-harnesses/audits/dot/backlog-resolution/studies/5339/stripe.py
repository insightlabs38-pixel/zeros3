import pathlib,json,numpy as np,hashlib,zlib,struct
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
try:
 import zstandard as zstd
except ModuleNotFoundError:
 import sys;sys.path.insert(0,'/tmp/zs-zstd5288-py');import zstandard as zstd
compress=zstd.ZstdCompressor(level=3).compress;decode=zstd.ZstdDecompressor().decompress
reports=[]
for fam,(X,Q,L) in [('sift',ns['sift']),('fashion',ns['fashion'])]:
 centers=ns['train'](L,256);ids=ns['ns']['assign'](X,centers);qcd=np.stack([np.sum((centers.astype(np.float64)-q.astype(np.float64))**2,axis=1) for q in Q]);choice=np.argsort(qcd,axis=1,kind='stable')
 X=np.rint(X*(255 if fam=='fashion' else 1)).astype(np.uint8);Q=np.rint(Q*(255 if fam=='fashion' else 1)).astype(np.uint8);L=np.rint(L*(255 if fam=='fashion' else 1)).astype(np.uint8)
 d=X.shape[1];D=np.stack([np.sum((X.astype(np.int64)-q.astype(np.int64))**2,axis=1) for q in Q])
 roworder=np.argsort(ids,kind='stable');rank=np.empty(len(X),dtype=np.int64);rank[roworder]=np.arange(len(X))
 dimorders={'native':np.arange(d),'variance':np.argsort(-np.var(L,axis=0,dtype=np.float64),kind='stable')}
 for rows in (16,64):
  rowblocks=[roworder[i:i+rows] for i in range(0,len(X),rows)];basewire=[compress(X[b].tobytes()) for b in rowblocks]
  for ordername,dimensions in dimorders.items():
   for width in ((32,64,96) if fam=='sift' else (128,256,384)):
    first=[];rest=[]
    for b in rowblocks:
     a=X[b][:,dimensions[:width]];z=X[b][:,dimensions[width:]];fa=compress(a.tobytes());fz=compress(z.tobytes());first.append(fa);rest.append(fz)
     restored=np.empty((len(b),d),dtype=np.uint8);restored[:,dimensions[:width]]=np.frombuffer(decode(fa),np.uint8).reshape(len(b),width);restored[:,dimensions[width:]]=np.frombuffer(decode(fz),np.uint8).reshape(len(b),d-width)
     assert np.array_equal(restored,X[b])
    total=sum(map(len,first))+sum(map(len,rest));baseline=sum(map(len,basewire));meta=len(rowblocks)*16+d*2
    for probes in (4,16):
     oldbytes=newbytes=oldreq=newreq=survivors=selected=0
     for qi,q in enumerate(Q):
      cand=np.flatnonzero(np.isin(ids,choice[qi,:probes]));selected+=len(cand)
      # Seed limited real selected rows in ascending logical ID order; explicit physical block full charges.
      seed=cand[:min(64,len(cand))];assert len(seed)>=10
      bound=np.partition(D[qi,seed],9)[9]
      prefix=np.sum((X[cand][:,dimensions[:width]].astype(np.int64)-q[dimensions[:width]].astype(np.int64))**2,axis=1)
      keep=cand[prefix<=bound];survivors+=len(keep)
      expected=cand[np.argsort(D[qi,cand],kind='stable')[:10]];got=keep[np.argsort(D[qi,keep],kind='stable')[:10]]
      assert np.array_equal(got,expected)
      allblock=set(rank[cand]//rows);tailblock=set(rank[keep]//rows)|set(rank[seed]//rows)
      oldbytes+=sum(len(basewire[b]) for b in allblock);oldreq+=len(allblock)
      newbytes+=sum(len(first[b]) for b in allblock)+sum(len(rest[b]) for b in tailblock);newreq+=len(allblock)+len(tailblock)
     r={'family':fam,'rows':rows,'order':ordername,'width':width,'probes':probes,'baseline_storage':baseline,'stripe_storage':total,'extra_directory_and_permutation':meta,'baseline_query_bytes':oldbytes,'stripe_query_bytes':newbytes,'baseline_requests':oldreq,'stripe_requests':newreq,'survivors':survivors,'selected':selected}
     reports.append(r);print(fam,rows,ordername,width,probes,round((total+meta)/baseline,3),round(newbytes/oldbytes,3),round(newreq/oldreq,3),round(survivors/selected,3),flush=True)
(base/'5339/out/stripe.json').write_text(json.dumps(reports,indent=2)+'\n')
