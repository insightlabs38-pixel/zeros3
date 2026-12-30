import pathlib,sys,json,struct,hashlib,numpy as np,scipy.io as sio
root=pathlib.Path(sys.argv[1]);source={x['name']:x for x in json.load(open('studies/4933/out/reference.json'))};results=[]
for x in json.load(open('studies/4939/out/source.json')):
 a=source[x['name']];path=root/x['file'];raw=path.read_bytes();m=sio.mmread(path).tocoo();assert tuple(m.shape)==(a['rows'],a['dim']) and m.nnz==a['entries'];w=a['width'];v=m.data.astype('<f'+str(w)).view('<u'+str(w));h=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',a['rows'],a['dim'],w));last=(-1,-1)
 for r,c,b in zip(m.row,m.col,v):
  k=(int(r),int(c));assert k>last;last=k;h.update(struct.pack('<QQQ',k[0],k[1],int(b)))
 assert h.hexdigest()==a['sourceSHA'];results.append(dict(name=x['name'],canonicalBytes=len(raw),canonicalSHA=hashlib.sha256(raw).hexdigest(),sourceSHA=h.hexdigest(),entries=m.nnz))
print(json.dumps(results,separators=(',',':')))
