import pathlib,sys,json,hashlib,math,gzip,struct,zlib,numpy as np
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4191/out/fixture-manifest.json').read_text());rows=[]
for f in mf:
 b=(out/f['name']).read_bytes();assert sha(b)==f['outputSHA']
 src=((out if f['control'] else root)/f['original']).read_bytes();assert sha(src)==f['sourceSHA'];raw=src[f['rawOffset']:f['rawOffset']+f['rawBytes']];assert sha(raw)==f['originalRawSHA']
 width=-f['bitpix']//8;axes=f['axes'];dt='>u'+str(width);image=np.frombuffer(raw,dtype=dt).reshape(tuple(reversed(axes)))
 h=next(q for q in parse(b) if q['zimage']);m={}
 for off in range(h['head'],h['data'],80):
  p=b[off:off+80];k=p[:8].decode().strip()
  if p[8:10]!=b'= ':continue
  v=p[10:].decode().strip();m[k]=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
 assert m['ZCMPTYPE']==f['algo'] and int(m['ZBITPIX'])==f['bitpix'] and int(m['TFIELDS'])==1 and m['TFORM1'].startswith('1PB')
 tile=[int(m['ZTILE'+str(i+1)]) for i in range(len(axes))];grid=[math.ceil(a/t) for a,t in zip(axes,tile)];assert math.prod(grid)==h['tableRows']
 dest=np.empty_like(image);tiles=[];compressed=0;exactTiles=0
 for i in range(h['tableRows']):
  n,off=struct.unpack_from('>ii',b,h['data']+i*h['rowBytes']);assert n>0 and off>=0 and off+n<=h['heapBytes'];z=b[h['data']+h['heapOffset']+off:h['data']+h['heapOffset']+off+n]
  j=i;origin=[];shape=[]
  for a,t,g in zip(axes,tile,grid):x=(j%g)*t;j//=g;origin.append(x);shape.append(min(t,a-x))
  count=math.prod(shape);q=gzip.decompress(z);assert len(q)==count*width
  p=np.frombuffer(q,dtype='u1').reshape(width,count).T.copy().tobytes() if f['algo']=='GZIP_2' else q
  vv=np.frombuffer(p,dtype=dt).reshape(tuple(reversed(shape)));selector=tuple(slice(x,x+n) for x,n in reversed(list(zip(origin,shape))));dest[selector]=vv
  exactTiles+=vv.tobytes()==image[selector].tobytes()
  compressed+=n;tiles.append(dict(row=i,wireSHA=sha(z),decodedSHA=sha(p),wireBytes=n,pixelCount=count,offset=h['data']+h['heapOffset']+off))
 same=dest.tobytes()==raw;diff=int(np.count_nonzero(dest!=image))
 rows.append(dict(**f,tileShape=tile,quantize=m.get('ZQUANTIZ','absent'),wireBytes=compressed,tiles=len(tiles),rawExact=same,differentWords=diff,exactTiles=exactTiles,tileRows=tiles))
print(json.dumps(rows,separators=(',',':')))
