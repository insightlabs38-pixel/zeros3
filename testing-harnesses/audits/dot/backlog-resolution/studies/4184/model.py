import pathlib,sys,json,hashlib,random,math,statistics,collections
import numpy as np
src=pathlib.Path('studies/4182/reference.py').read_text().split('root=pathlib.Path(sys.argv[1])',1)[0];exec(src)
base=pathlib.Path(sys.argv[1]);x=json.loads(pathlib.Path('studies/4178/out/result.json').read_text());result=[]
for f in x['sources']:
 if not f['physical']:continue
 b=(base/f['name']).read_bytes();assert sha(b)==f['sha']
 for i,h in enumerate(f['physical']):
  if h['kind'] not in ('PRIMARY','IMAGE') or len(h['axes'])!=2 or h['bitpix'] not in (8,16,32) or h['logical']<=50000:continue
  w=h['bitpix']//8;nx,ny=h['axes'];image=np.frombuffer(b[h['data']:h['data']+h['logical']],dtype='>u'+str(w)).reshape(ny,nx)
  rng=random.Random(4184);qs=collections.defaultdict(list)
  for name,wx,wy in [('tiny',4,4),('small',32,32),('medium',128,128),('row',nx,1),('column',1,ny)]:
   for k in range(24):
    a=rng.randrange(nx);c=rng.randrange(ny)
    a=min(a,max(0,nx-wx));c=min(c,max(0,ny-wy));qs[name].append((a,c,min(nx,a+wx),min(ny,c+wy)))
  shapes=[('row',nx,1),('strip256x8',256,8),('tile64',64,64),('tile128',128,128),('strip1024x4',1024,4),('whole',nx,ny)]
  res=[]
  for name,tx,ty in shapes:
   tiles={};rebuilt=np.empty_like(image);wire=0
   for y in range(0,ny,ty):
    for a in range(0,nx,tx):
     raw=image[y:y+ty,a:a+tx].tobytes();c=comp(raw,w,32);d=uncomp(c,w,32,len(raw)//w);assert d==raw
     dy=min(ty,ny-y);dx=min(tx,nx-a);tile=np.frombuffer(d,dtype=image.dtype).reshape(dy,dx)
     rebuilt[y:y+dy,a:a+dx]=tile;tiles[(a//tx,y//ty)]=(len(c),tile);wire+=len(c)
   assert rebuilt.tobytes()==image.tobytes()
   costs={}
   for label,rr in qs.items():
    sb=cb=ub=nb=0;ratios=[]
    for a,y,z,v in rr:
     dst=np.empty((v-y,z-a),dtype=image.dtype);selected=0
     for gy in range(y//ty,(v-1)//ty+1):
      for gx in range(a//tx,(z-1)//tx+1):
       n,tile=tiles[gx,gy];xx=gx*tx;yy=gy*ty
       x0,x1=max(a,xx),min(z,xx+tile.shape[1]);y0,y1=max(y,yy),min(v,yy+tile.shape[0])
       dst[y0-y:y1-y,x0-a:x1-a]=tile[y0-yy:y1-yy,x0-xx:x1-xx]
       cb+=n;ub+=tile.nbytes;selected+=n;nb+=1
     assert dst.tobytes()==image[y:v,a:z].tobytes();sb+=dst.nbytes;ratios.append(selected)
    costs[label]=dict(queryCount=len(rr),requestedBytes=sb,compressedBodyBytes=cb,decodedTileBytes=ub,tiles=nb,medianCompressedBytes=statistics.median(ratios))
   res.append(dict(shape=name,tileX=tx,tileY=ty,tiles=len(tiles),wireBytes=wire,modelBytes=math.ceil((wire+len(tiles)*8)/2880)*2880,costs=costs))
  result.append(dict(file=f['name'],hdu=i,width=nx,height=ny,bitpix=h['bitpix'],rawBytes=image.nbytes,actualSHA=sha(image.tobytes()),arms=res))
print(json.dumps(result,indent=2))
