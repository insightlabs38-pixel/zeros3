"""Original compressed LevelDB point semantic receipt and selected source-block economics."""
import pathlib,sys,json,hashlib,random,struct,plyvel
root=pathlib.Path(sys.argv[1]);external=pathlib.Path(sys.argv[2]);s=pathlib.Path('studies/4708/reference.py').read_text();ns={};exec(s[:s.index("out=[]\nfor r in src['rows']:")],ns);sha=lambda b:hashlib.sha256(b).hexdigest();src=json.load(open('studies/4707/out/source.json'));proof=json.load(open('studies/4708/out/reference.json'))['rows'];out=[]
for r,pr in zip(src['rows'],proof):
 p=root/r['profile'];db=plyvel.DB(str(external/r['profile']),create_if_missing=False);keys=[k for k,_ in db];rng=random.Random(4711);selected=rng.sample(keys,min(128,len(keys)))+[f'key/{i:05}'.encode() for i in rng.sample(range(512),128)]+[b'\x00absent',b'zzzzzz']
 blocks=[];wal={}
 for t in pr['tables']:
  b=(p/f"{t['number']:06}.ldb").read_bytes();assert sha(b)==t['sha']
  for x in t['blocks']:
   at,n=x['offset'],x['bytes'];decoded=ns['block'](b,at,n);assert sha(decoded)==x['sha'];rows=[(ns['ik'](k),v) for k,v in ns['entries'](decoded)];assert rows;blocks.append(dict(table=t['number'],offset=at,bytes=n+5,first=rows[0][0][0],last=rows[-1][0][0],maxSeq=max(k[1] for k,v in rows),storedSHA=sha(b[at:at+n+5])))
 for w in pr['wal']:
  b=(p/f"{w['number']:06}.log").read_bytes();records,fr=ns['logs'](b)
  for rec in records:
   for (k,seq,t),v in ns['batch'](rec):
    if k not in wal or wal[k][0]<seq:wal[k]=(seq,t,v)
 counts=dict(queries=0,found=0,fullBytes=0,rangeBytes=0,rankBytes=0,fullBlocks=0,rangeBlocks=0,rankBlocks=0);points=[]
 for k in selected:
  expected=db.get(k);maybe=[x for x in blocks if x['first']<=k<=x['last']];ordered=sorted(maybe,key=lambda x:-x['maxSeq']);best=wal.get(k);reads=0;physical=0
  for x in ordered:
   if best is not None and best[0]>=x['maxSeq']:continue
   with (p/f"{x['table']:06}.ldb").open('rb') as f:f.seek(x['offset']);raw=f.read(x['bytes'])
   assert sha(raw)==x['storedSHA'];decoded=ns['block'](raw,0,len(raw)-5);reads+=1;physical+=len(raw)
   for ik,v in ns['entries'](decoded):
    u,seq,t=ns['ik'](ik)
    if u==k and (best is None or best[0]<seq):best=(seq,t,v)
  got=None if best is None or best[1]==0 else best[2];assert got==expected
  counts['queries']+=1;counts['found']+=got is not None;counts['fullBytes']+=sum(x['bytes'] for x in blocks);counts['fullBlocks']+=len(blocks);counts['rangeBytes']+=sum(x['bytes'] for x in maybe);counts['rangeBlocks']+=len(maybe);counts['rankBytes']+=physical;counts['rankBlocks']+=reads
  points.append(dict(key=k.hex(),found=got is not None,bytes=len(got) if got is not None else 0,sha=sha(got) if got is not None else '',sequence=best[0] if best is not None else None,type=best[1] if best is not None else None,rangeBlocks=len(maybe),selectedBlocks=reads,rangeBytes=sum(x['bytes'] for x in maybe),selectedBytes=physical))
 db.close();out.append(dict(profile=r['profile'],**counts,points=points))
print(json.dumps(dict(rows=out),separators=(',',':')))
