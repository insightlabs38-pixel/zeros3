"""Actual crossed tile-grid partial reconstruction, each query opens only exact dependent ranges."""
import pathlib,sys,json,struct,hashlib,math,random,numpy as np
root=pathlib.Path(sys.argv[1]);derived=pathlib.Path(sys.argv[2]);sha=lambda b:hashlib.sha256(b).hexdigest()
# Compose previously tested independent format algorithms, not new production code.
s=pathlib.Path('studies/4363/reference.py').read_text();exec(s[:s.index('rows=[]\nfor f in meta:')]);hencode=encode
s=pathlib.Path('studies/4274/reference.py').read_text();exec(s[s.index('def roundstep('):s.index('witness=json.loads')])
s=pathlib.Path('studies/4365/reference.py').read_text();exec(s[s.index('def decode('):s.index('rows=[]\nfor idx')]);pencode=encode;pdecode=decode
P=json.loads(pathlib.Path('studies/4369/out/pmeta.json').read_text());H=json.loads(pathlib.Path('studies/4369/out/hmeta.json').read_text())
def shape(f,t):
 nx,ny=f['axes'];tx,ty=f['tile'];gx=(nx+tx-1)//tx;i=t['row'];x,y=i%gx*tx,i//gx*ty
 return x,y,min(nx,x+tx),min(ny,y+ty)
def dependent(target,carrier,t):
 a=shape(target,t);tx,ty=carrier['tile'];nx,ny=carrier['axes'];gx=(nx+tx-1)//tx
 return [y*gx+x for y in range(a[1]//ty,(a[3]-1)//ty+1) for x in range(a[0]//tx,(a[2]-1)//tx+1)]
def readwire(fd,t):
 fd.seek(t['offset']);z=fd.read(t['wireBytes']);assert sha(z)==t['wireSHA'];return z
def readtile(fd,carrier,t,isH):
 z=readwire(fd,t);x,y,X,Y=shape(carrier,t)
 if isH:
  co,_,_=coefficients(z);v=inverse(co)
 else:v=np.asarray(pdecode(z,t['count']),dtype=np.int64).reshape(Y-y,X-x)
 assert sha(v.astype('>i'+str(t['width'])).tobytes())==t['decodedSHA'];return v
rows=[]
for p in P:
 h=next(x for x in H if x['file']==p['file'].replace('PLIO_1','HCOMPRESS_1'))
 assert h['tile']!=p['tile']
 for target,carrier,isH in ((p,h,True),(h,p,False)):
  actuals=[]
  for f in (target,carrier):
   b=(derived/f['file']).read_bytes();assert sha(b)==f['sourceSHA']
  with (derived/target['file']).open('rb') as tf,(derived/carrier['file']).open('rb') as cf:
   # Target recipe is extracted and charged separately from each read query.
   recipe={}
   if not isH:
    for t in target['tiles']:recipe[t['row']]=read_recipe(readwire(tf,t))
   rng=random.Random(4370+len(target['tiles']))
   arms=[(1,[rng.randrange(len(target['tiles']))]),(4,rng.sample(range(len(target['tiles'])),min(4,len(target['tiles'])))),(16,rng.sample(range(len(target['tiles'])),min(16,len(target['tiles'])))),(len(target['tiles']),list(range(len(target['tiles']))))]
   for k,selection in arms:
    cache={};reads=0;decoded=0;raw=0;targetWire=0;deps=0
    for i in selection:
     t=target['tiles'][i];x,y,X,Y=shape(target,t);out=np.empty((Y-y,X-x),dtype=np.int64);cover=np.zeros(out.shape,dtype=np.uint8)
     idx=dependent(target,carrier,t);deps+=len(idx)
     for j in idx:
      a=carrier['tiles'][j];u,v,U,V=shape(carrier,a);l,r=max(x,u),min(X,U);top,bot=max(y,v),min(Y,V)
      assert l<r and top<bot
      if j not in cache:
       cache[j]=readtile(cf,carrier,a,isH);reads+=a['wireBytes'];decoded+=a['count']*a['width']
      out[top-y:bot-y,l-x:r-x]=cache[j][top-v:bot-v,l-u:r-u];cover[top-y:bot-y,l-x:r-x]+=1
     assert np.all(cover==1) and sha(out.astype('>i'+str(t['width'])).tobytes())==t['decodedSHA']
     z=pencode(out.ravel().tolist(),False) if isH else hencode(out,*recipe[i])
     assert sha(z)==t['wireSHA'];raw+=t['count']*t['width'];targetWire+=len(z)
    assert reads==sum(carrier['tiles'][j]['wireBytes'] for j in cache)
    actuals.append(dict(selection=len(selection),carrierTiles=len(cache),dependencies=deps,carrierRead=reads,carrierDecoded=decoded,targetRaw=raw,targetWire=targetWire))
  rows.append(dict(target=target['file'],carrier=carrier['file'],targetGeometry=target['tile'],carrierGeometry=carrier['tile'],targetTiles=len(target['tiles']),carrierTiles=len(carrier['tiles']),carrierFull=sum(t['wireBytes'] for t in carrier['tiles']),recipeBytes=sum(4+(len(r[2])+7)//8 for r in recipe.values()),arms=actuals));print(rows[-1]['target'],actuals[0],file=sys.stderr,flush=True)
print(json.dumps({'rows':rows},separators=(',',':')))
