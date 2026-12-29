import pathlib,sys,hashlib,json,struct,scipy.io as sio,numpy as np
p=pathlib.Path(sys.argv[1]);o=json.load(open('studies/3351/out/result.json'));out=[]
for r in o['receipts']:
 f=p/(r['name']+'.mtx');b=f.read_bytes();c=sio.mmread(f).tocsr();c.sum_duplicates();c.eliminate_zeros();m=c.tocoo();order=np.lexsort((m.row,m.col));h=hashlib.sha256();h.update(b'ZeroS3 sparse count values v1\x00');h.update(struct.pack('<QQ',*m.shape))
 for i in order:h.update(struct.pack('<QQQ',int(m.col[i]),int(m.row[i]),int(m.data[i])))
 assert h.hexdigest()==r['source_sha'] and c.nnz==r['canonical_nonzero'];out.append(dict(name=r['name'],sha=hashlib.sha256(b).hexdigest(),bytes=len(b),source_sha=h.hexdigest(),nonzero=c.nnz,exact=True))
print(json.dumps(out,indent=2))
