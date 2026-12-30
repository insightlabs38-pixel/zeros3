import pathlib,sys,json,gzip,hashlib,re
a=pathlib.Path(sys.argv[1]);b=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
def records(raw):
 at=[q.start() for q in re.finditer(br'(?m)^>',raw)];assert at[0]==0
 return [raw[x:y] for x,y in zip(at,at[1:]+[len(raw)])]
cohorts=[('yeast',a/'est.fa.gz',a/'mrna.fa.gz'),('worm',b/'mrna.fa.gz',b/'refMrna.fa.gz')]
# Actual raw SHA from independently pinned previous producer receipts.
expected={'yeast':('b0018744caf8298e5ef8c7cd825319b5cb47960dabc2144c34eb826b983777b4','b3aa2515480a5ca6a399f8204ad34be4bc208cfdd7eb99f7390ae1257ed34faf'),'worm':('518201cae598d20813fb3067c5293e8c0fd525712bfd3d8afa4b7e0411643126','b023b66a848844d42cc7fd3ea2b326de2b7e9b2ea044de7092473c345cef0aeb')}
result=[]
for name,p,q in cohorts:
 raw=gzip.decompress(p.read_bytes());new=gzip.decompress(q.read_bytes())
 # Prior 4133 and4155 acquisition scripts verify official compressed
 # provider MD5/SHA; record both raw source identities explicitly here.
 a0,b0=records(raw),records(new);n=len(a0);assert n in (34915,9547)
 assert (sha(raw),sha(new))==expected[name]
 # Each variant is controlled from pinned actual records, not a newly
 # acquired independent source. Stable append, sparse removal, reorder.
 variants=[('base',a0),('identical',a0),('append',a0+b0[:min(512,len(b0))]),('filtered',[v for i,v in enumerate(a0) if (i+1)%100!=0]),('reverse',a0[::-1])]
 z=[]
 for v,rr in variants:
  body=b''.join(rr);fn=f'{name}-{v}.fa';(out/fn).write_bytes(body);z.append(dict(name=v,file=fn,bytes=len(body),sha=sha(body),records=len(rr)))
 result.append(dict(name=name,sourceRawSHA=sha(raw),additionalRawSHA=sha(new),variants=z))
print(json.dumps(result,separators=(',',':')))
