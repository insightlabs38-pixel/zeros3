import pathlib,sys,json,hashlib,struct,math,gzip,numpy as np
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
exec(pathlib.Path("studies/4182/reference.py").read_text().split("root=pathlib.Path(sys.argv[1])",1)[0])
root=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4284/out/result.json').read_text());orig=json.loads(pathlib.Path('studies/4252/out/result.json').read_text());rows=[]
for f in mf:
 s=next(x for x in orig if x['file']==f['original']);b=(root/s['file']).read_bytes();assert sha(b)==s['sha'];z=(encoded/f['file']).read_bytes();assert sha(z)==f['compressedSHA'];h=parse(z)[1]
 assert h['rowBytes']==320 and h['tableRows']==f['tileRows'];main=np.frombuffer(b[s['dataOffset']:s['dataOffset']+s['rows']*s['rowBytes']],dtype='u1').reshape(s['rows'],s['rowBytes']);rebuilt=np.empty_like(main);tiles=[]
 for row in range(h['tableRows']):
  start=row*f['actualTile'];n=min(f['actualTile'],s['rows']-start);parts=[]
  for c in s['columns']:
   length,off=struct.unpack_from('>qq',z,h['data']+row*h['rowBytes']+c['index']*16);assert length>0 and off>=0 and off+length<=h['heapBytes']
   at=h['data']+h['heapOffset']+off;wire=z[at:at+length];w=c['width'];algo=f['algorithms'][c['index']]
   if algo=='RICE_1':
    assert c['code']=='J';plain,_=reference(wire,w,32,n);raw=np.frombuffer(plain,dtype='u1').reshape(n,w)
   else:
    plain=gzip.decompress(wire);assert len(plain)==n*w
    raw=np.frombuffer(plain,dtype='u1').reshape(w,n).T.copy() if algo=='GZIP_2' else np.frombuffer(plain,dtype='u1').reshape(n,w)
   expected=main[start:start+n,c['offset']:c['offset']+w];assert np.array_equal(raw,expected),(f['file'],row,c['index'])
   rebuilt[start:start+n,c['offset']:c['offset']+w]=raw
   parts.append(dict(column=c['index'],algorithm=algo,offset=at,wireBytes=length,wireSHA=sha(wire),rawBytes=n*w,rawSHA=sha(raw.tobytes()),width=w,rows=n))
  tiles.append(dict(row=row,start=start,count=n,parts=parts))
 assert sha(rebuilt.tobytes())==f['originalRawSHA']
 rows.append(dict(file=f['file'],sourceSHA=f['compressedSHA'],originalRawSHA=f['originalRawSHA'],rows=f['rows'],rowBytes=f['rowBytes'],tile=f['actualTile'],columns=s['columns'],tiles=tiles))
print(json.dumps(rows,separators=(',',':')))
