import pathlib,sys,json,hashlib,struct,math,collections
import numpy as np
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
root=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2]);sha=lambda b:hashlib.sha256(b).hexdigest()
mf=json.loads(pathlib.Path('studies/4188/out/result.json').read_text());fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text());rows=[]
for f in mf:
 if f['algo']!='HCOMPRESS_1' or f['status']!='exact':continue
 name=f'{f["file"]}-{f["hdu"]}-HCOMPRESS_1.fits';b=(encoded/name).read_bytes();assert sha(b)==f['sha']
 src=(root/f['file']).read_bytes();orig=next(q for q in fit['sources'] if q['name']==f['file'])['physical'][f['hdu']]
 w=orig['bitpix']//8;nx,ny=orig['axes'];original=src[orig['data']:orig['data']+orig['logical']];assert sha(original)==f['rawSHA'];image=np.frombuffer(original,dtype='>i'+str(w)).reshape(ny,nx)
 h=next(q for q in parse(b) if q['zimage']);m={}
 for off in range(h['head'],h['data'],80):
  p=b[off:off+80];k=p[:8].decode().strip()
  if p[8:10]!=b'= ':continue
  v=p[10:].decode().strip();m[k]=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
 assert m['ZCMPTYPE']=='HCOMPRESS_1' and m['TFORM1'].startswith('1PB') and int(m['TFIELDS'])==1
 tx,ty=int(m['ZTILE1']),int(m['ZTILE2']);gx,gy=math.ceil(nx/tx),math.ceil(ny/ty);assert gx*gy==h['tableRows']
 tiles=[];planeMax=0;bigDC=0;nonSquare=0;sqDist=collections.Counter()
 for i in range(h['tableRows']):
  n,off=struct.unpack_from('>ii',b,h['data']+i*h['rowBytes']);assert n>=26 and off>=0 and off+n<=h['heapBytes'];at=h['data']+h['heapOffset']+off;wire=b[at:at+n]
  x,y=(i%gx)*tx,(i//gx)*ty;dx,dy=min(tx,nx-x),min(ty,ny-y);count=dx*dy
  magic,cy,cx,scale,dc,p0,p1,p2=struct.unpack('>2siiiqBBB',wire[:25]);assert magic==b'\xdd\x99' and (cx,cy)==(dx,dy) and scale==0
  tile=image[y:y+dy,x:x+dx];raw=tile.tobytes();pmax=max(p0,p1,p2);planeMax=max(planeMax,pmax);bigDC+=not -(1<<31)<=dc<(1<<31);nonSquare+=dx!=dy
  if dx==dy and dx>1 and dx&(dx-1)==0:
   # The published normalized transform's nominal DC; producer integer
   # rounding can change this. Measure, do not assert a simplistic identity.
   ideal=int(tile.astype('int64').sum());den=dx//2;sqDist[dc*den-ideal]+=1
  tiles.append(dict(row=i,offset=at,wireBytes=n,count=count,width=w,shape=[dx,dy],wireSHA=sha(wire),decodedSHA=sha(raw),dc=dc,planes=[p0,p1,p2]))
 rows.append(dict(file=name,sourceSHA=f['sha'],rawSHA=f['rawSHA'],axes=[nx,ny],tile=[tx,ty],tiles=tiles,maxPlanes=planeMax,largeDC=bigDC,nonSquare=nonSquare,squareDCResidual=dict(sorted(sqDist.items()))))
print(json.dumps(rows,separators=(',',':')))
