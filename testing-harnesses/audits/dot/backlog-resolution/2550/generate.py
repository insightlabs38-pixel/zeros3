import pathlib,json,hashlib,numpy as np,blosc2
p=pathlib.Path(__file__).parent;sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
files=json.loads((p.parent/'2543/fixtures.json').read_text())+[r for r in json.loads((p.parent/'2537/fixtures.json').read_text()) if r['name'] in ('map-old','point-old')]
for r in files:
 path=pathlib.Path(r['path']);assert sha(path.read_bytes())==r['sha'];a=blosc2.open(str(path),mode='r');shape=a.shape
 queries=[]
 for step in (1,2,3):
  sel=tuple(slice((n//7 if step==3 else 0),n,step) for n in shape)
  box=','.join(f'{x.start}:{x.stop}:{x.step}'for x in sel)
  q=a[sel] if shape else a[...]
  # Preserve exact floating/complex bit patterns; byte-order conversion only.
  q=np.ascontiguousarray(q)
  expected=q.byteswap().view(q.dtype.newbyteorder('<')) if q.dtype.byteorder=='>' else q
  queries.append(dict(region=box,rawSHA=sha(q.tobytes()),canonicalSHA=sha(expected.tobytes()),dtype=expected.dtype.str,shape=[len(range(x.start,x.stop,x.step)) for x in sel]))
 rows.append(dict(name=r['name'],path=r['path'],sha=r['sha'],queries=queries))
(p/'fixtures.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
print('actual step/canonical fixtures',len(rows),'queries',sum(len(r['queries'])for r in rows))
