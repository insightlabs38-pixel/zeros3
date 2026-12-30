import pathlib,sys,json,hashlib,struct,math,collections
import numpy as np
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
root=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
mf=json.loads(pathlib.Path('studies/4188/out/result.json').read_text());fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text());rows=[]
def decode(wire,count):
 assert len(wire)%2==0 and len(wire)>=14
 words=struct.unpack('>'+'H'*(len(wire)//2),wire)
 assert words[:3]==(0,7,65436) and words[3]+32768*words[4]==len(words) and words[5:7]==(0,0)
 high=1;i=7;result=[];opcounts=collections.Counter()
 while i<len(words):
  w=words[i];i+=1;assert w<32768
  op,v=w>>12,w&4095;opcounts[op]+=1
  if op==1:
   assert i<len(words) and words[i]<32768
   high=v+(words[i]<<12);i+=1
  elif op in (2,3,6,7):
   high+=v if op in (2,6) else -v
  assert 0<=high<1<<24
  if op in (0,4,5):
   assert v>0 and len(result)+v<=count
   if op==0:result.extend([0]*v)
   elif op==4:result.extend([high]*v)
   else:result.extend([0]*(v-1));result.append(high)
  elif op in (6,7):
   assert len(result)<count;result.append(high)
 assert len(result)==count
 return result,opcounts
for f in mf:
 if f['algo']!='PLIO_1' or f['status']!='exact':continue
 name=f'{f["file"]}-{f["hdu"]}-PLIO_1.fits';b=(encoded/name).read_bytes();assert sha(b)==f['sha']
 src=(root/f['file']).read_bytes();orig=next(q for q in fit['sources'] if q['name']==f['file'])['physical'][f['hdu']]
 w=orig['bitpix']//8;nx,ny=orig['axes'];original=src[orig['data']:orig['data']+orig['logical']];assert sha(original)==f['rawSHA'];image=np.frombuffer(original,dtype='>u'+str(w)).reshape(ny,nx)
 h=next(q for q in parse(b) if q['zimage']);m={}
 for off in range(h['head'],h['data'],80):
  p=b[off:off+80];k=p[:8].decode().strip()
  if p[8:10]!=b'= ':continue
  v=p[10:].decode().strip();m[k]=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
 assert m['ZCMPTYPE']=='PLIO_1' and m['TFORM1'].startswith('1PI') and int(m['TFIELDS'])==1
 tx,ty=int(m['ZTILE1']),int(m['ZTILE2']);gx,gy=math.ceil(nx/tx),math.ceil(ny/ty);assert gx*gy==h['tableRows']
 restored=np.empty_like(image);tiles=[];ops=collections.Counter()
 for i in range(h['tableRows']):
  n,off=struct.unpack_from('>ii',b,h['data']+i*h['rowBytes']);assert n>0 and off>=0 and off+2*n<=h['heapBytes']
  at=h['data']+h['heapOffset']+off;wire=b[at:at+2*n]
  x,y=(i%gx)*tx,(i//gx)*ty;dx,dy=min(tx,nx-x),min(ty,ny-y);count=dx*dy
  pixels,counts=decode(wire,count);assert max(pixels)<1<<(8*w);data=np.array(pixels,dtype='>u'+str(w)).reshape(dy,dx);assert np.array_equal(data,image[y:y+dy,x:x+dx]),(name,i)
  restored[y:y+dy,x:x+dx]=data;ops.update(counts)
  tiles.append(dict(row=i,offset=at,wireBytes=len(wire),count=count,width=w,wireSHA=sha(wire),decodedSHA=sha(data.tobytes())))
 assert restored.tobytes()==original
 rows.append(dict(file=name,sourceSHA=f['sha'],rawSHA=f['rawSHA'],axes=[nx,ny],tile=[tx,ty],tiles=tiles,opcounts=dict(sorted(ops.items()))))
print(json.dumps(rows,separators=(',',':')))
