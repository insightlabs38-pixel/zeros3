import pathlib,sys,json,struct,hashlib,numpy as np,scipy.io as sio
root=pathlib.Path(sys.argv[1]);res=[];general={x['name']:x for x in json.load(open('studies/4943/out/external-reference.json'))}
for a in json.load(open('studies/4942/out/source.json')):
 path=root/a['file'];raw=path.read_bytes();lines=raw.splitlines();assert lines[0].decode().endswith(' '+a['mode']);shape=tuple(map(int,lines[1].split()));assert shape[2]==a['stored'];m=sio.mmread(path).tocoo();assert tuple(m.shape)==(a['rows'],a['dim']) and m.nnz==a['expanded'];w=a['width'];v=m.data.astype('<f'+str(w)).view('<u'+str(w));h=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',a['rows'],a['dim'],w));last=(-1,-1)
 for r,c,b in sorted((int(r),int(c),int(b))for r,c,b in zip(m.row,m.col,v)):
  k=(r,c);assert k>last;last=k;h.update(struct.pack('<QQQ',r,c,b))
 assert h.hexdigest()==a['sourceSHA'];res.append(dict(name=a['name'],compactBytes=len(raw),generalBytes=general[a['name']]['canonicalBytes'],compactSHA=hashlib.sha256(raw).hexdigest(),sourceSHA=h.hexdigest(),stored=a['stored'],expanded=m.nnz))
print(json.dumps(res,separators=(',',':')))
