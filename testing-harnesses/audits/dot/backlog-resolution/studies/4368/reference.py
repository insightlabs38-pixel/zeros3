"""Exact cross-codec FITS geometry and selected dependency-byte costs."""
import pathlib,json,random,hashlib,statistics,sys
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
P=json.loads(pathlib.Path('studies/4268/out/result.json').read_text());H=json.loads(pathlib.Path('studies/4271/out/result.json').read_text())
def shape(f,t):
 nx,ny=f['axes'];tx,ty=f['tile'];gx=(nx+tx-1)//tx;i=t['row'];x,y=i%gx*tx,i//gx*ty
 return x,y,min(nx,x+tx),min(ny,y+ty)
def overlap(a,b):return a[0]<b[2] and b[0]<a[2] and a[1]<b[3] and b[1]<a[3]
def dependent(target,carrier,t):
 a=shape(target,t);tx,ty=carrier['tile'];nx,ny=carrier['axes'];gx=(nx+tx-1)//tx
 return [y*gx+x for y in range(a[1]//ty,(a[3]-1)//ty+1) for x in range(a[0]//tx,(a[2]-1)//tx+1)]
def aggregate(v):return dict(min=min(v),median=statistics.median(v),max=max(v),total=sum(v))
rows=[]
for p in P:
 h=next(x for x in H if x['file']==p['file'].replace('PLIO_1','HCOMPRESS_1'))
 for f in (p,h):
  b=(root/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];assert all(sha(b[t['offset']:t['offset']+t['wireBytes']])==t['wireSHA'] for t in f['tiles'])
 for target,carrier in ((p,h),(h,p)):
  a,b=target['tiles'],carrier['tiles'];total=sum(t['wireBytes'] for t in b);deps=[];wire=[];decoded=[];raw=[];raw_needed=[];width=a[0]['width']
  for t in a:
   idx=dependent(target,carrier,t)
   assert idx==[i for i,u in enumerate(b) if overlap(shape(target,t),shape(carrier,u))]
   deps.append(idx);wire.append(sum(b[j]['wireBytes'] for j in idx));decoded.append(sum(b[j]['count']*width for j in idx));raw.append(t['wireBytes']);raw_needed.append(t['count']*width)
  # Same selection and union dependency planning, random orders and duplicates.
  rng=random.Random(4368+len(a));arms=[]
  for k in (1,4,16,64,len(a)):
   n=min(k,len(a));qs=[]
   for rep in range(9 if n<len(a) else 1):
    sel=rng.sample(range(len(a)),n);union=sorted(set(j for i in sel for j in deps[i]))
    direct=sum(a[i]['wireBytes'] for i in sel);cost=sum(b[j]['wireBytes'] for j in union);naive=sum(wire[i] for i in sel)
    qs.append(dict(direct=direct,carrier=cost,naive=naive,carrierTiles=len(union),targetTiles=len(sel)))
   arms.append(dict(n=n,query=qs))
  rows.append(dict(target=target['file'],carrier=carrier['file'],targetGeometry=target['tile'],carrierGeometry=carrier['tile'],targetTiles=len(a),carrierTiles=len(b),carrierFull=total,targetFull=sum(raw),targetRead=aggregate(raw),carrierRead=aggregate(wire),carrierDecode=aggregate(decoded),requiredRaw=aggregate(raw_needed),dependencyCount=aggregate([len(x) for x in deps]),arms=arms))
print(json.dumps({'rows':rows},separators=(',',':')))
