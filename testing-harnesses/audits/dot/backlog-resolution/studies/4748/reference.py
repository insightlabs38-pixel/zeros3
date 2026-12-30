import pathlib,sys,json,hashlib,struct
sha=lambda b:hashlib.sha256(b).hexdigest()
ordinary=pathlib.Path(sys.argv[1]);simple=pathlib.Path(sys.argv[2]);src=json.load(open('studies/4717/out/source.json'))['rows'];m=json.load(open('studies/4747/out/reference.json'));out=[]
def flatten(q,path=[]):
 yield from ((path,i,s) for i,s in enumerate(q['segments']))
 for j,x in enumerate(q['children']):yield from flatten(x,path+[j])
for i,r in enumerate(m):
 if i<len(src):a=src[i];assert a['profile']==r['profile'];z=(ordinary/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];bs=a['blockSize']
 else:p=simple/r['profile'];z=p.read_bytes();a=json.load(open('studies/4724/out/source.json' if r['profile']=='strings.duckdb' else 'studies/4734/out/source.json'));assert sha(z)==a['sourceSHA'];bs=a['blockSize']
 rows=[];last=None;reads=0;none=0;size=0
 for t in r['tables']:
  for c in t['columns']:
   for path,j,s in flatten(c['receipt']):
    if s['block']<0 or not s['hasByteSize']:none+=1;continue
    at=12288+s['block']*bs+8+s['offset'];b=z[at:at+s['byteSize']];assert 0<len(b)==s['byteSize'] and s['offset']+len(b)<=bs-8
    if s['block']!=last:reads+=1;last=s['block']
    rows.append(dict(table=t['table'],rowGroup=c['rowGroup'],column=c['column'],path=path,segment=j,block=s['block'],offset=s['offset'],bytes=len(b),sha=sha(b)));size+=len(b)
 out.append(dict(profile=r['profile'],sourceSHA=sha(z),allocationBytes=bs,unknownOrInline=none,rows=rows,naivePhysical=len(rows)*bs,cachedPhysical=reads*bs,selectedBytes=size))
print(json.dumps(out,separators=(',',':')))
