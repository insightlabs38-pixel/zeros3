import pathlib,sys,json,hashlib,struct,math,gzip,zlib,collections
import numpy as np
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
# Independent official Rice functions from 4182 (includes no file I/O at import).
exec(pathlib.Path('studies/4182/reference.py').read_text().split('root=pathlib.Path(sys.argv[1])',1)[0])
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4186/out/fixture-manifest.json').read_text());fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text())
rows=[]
for f in mf:
 b=(out/f['name']).read_bytes();assert sha(b)==f['outputSHA'];src=(root/f['original']).read_bytes();assert sha(src)==f['sourceSHA']
 orig=next(q for q in fit['sources'] if q['name']==f['original'])['physical'][f['hdu']]
 width=f['bitpix']//8;nx,ny=f['axes'];raw=src[orig['data']:orig['data']+orig['logical']];assert sha(raw)==f['originalRawSHA'];image=np.frombuffer(raw,dtype='>u'+str(width)).reshape(ny,nx)
 h=next(q for q in parse(b) if q['zimage'])
 m={}
 for off in range(h['head'],h['data'],80):
  p=b[off:off+80];k=p[:8].decode().strip()
  if p[8:10]!=b'= ':continue
  v=p[10:].decode().strip();m[k]=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
 assert m['ZCMPTYPE']==f['algo'] and m['TFORM1'].startswith('1PB') and int(m['TFIELDS'])==1,(f,m)
 tx,ty=int(m['ZTILE1']),int(m['ZTILE2']);gx,gy=math.ceil(nx/tx),math.ceil(ny/ty);assert gx*gy==h['tableRows']
 restored=np.empty_like(image);wire=0;matches=0;tileRows=[]
 for i in range(h['tableRows']):
  n,off=struct.unpack_from('>ii',b,h['data']+i*h['rowBytes']);assert n>0 and off>=0 and off+n<=h['heapBytes'];z=b[h['data']+h['heapOffset']+off:h['data']+h['heapOffset']+off+n];wire+=n
  x,y=(i%gx)*tx,(i//gx)*ty;dx,dy=min(tx,nx-x),min(ty,ny-y);count=dx*dy
  if f['algo']=='RICE_1':
   p=uncomp(z,width,32,count);match=comp(p,width,32)==z
  else:
   q=gzip.decompress(z);assert len(q)==count*width
   if f['algo']=='GZIP_2':p=np.frombuffer(q,dtype='u1').reshape(width,count).T.copy().tobytes()
   else:p=q
   # Test exact bytes under independent standard zlib levels; not an
   # assumption that all encoders choose the same deflate token stream.
   match=False
   for level in range(1,10):
    c=zlib.compressobj(level,zlib.DEFLATED,31);r=c.compress(q)+c.flush()
    if r==z:match=True;break
  matches+=match;tile=np.frombuffer(p,dtype=image.dtype).reshape(dy,dx);restored[y:y+dy,x:x+dx]=tile
  tileRows.append(dict(row=i,wireSHA=sha(z),decodedSHA=sha(p),wireBytes=n,pixelCount=count,offset=h['data']+h['heapOffset']+off,canonicalMatch=match))
 assert restored.tobytes()==raw,(f['name'],sha(restored.tobytes()),sha(raw))
 rows.append(dict(**f,tiles=len(tileRows),wireBytes=wire,canonicalMatches=matches,geometry=[tx,ty],tileRows=tileRows))
print(json.dumps(rows,separators=(',',':')))
