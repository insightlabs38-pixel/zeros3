import pathlib,sys,json,hashlib,struct,gzip,numpy as np,collections
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
base=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4295/out/result.json').read_text());rows=[]
for f in mf:
 assert f['status']=='compressed';original=(base/f['original']).read_bytes();assert sha(original)==f['sourceSHA'];orig=parse(original)[1];isP=f['original'].startswith('1PJ');dsize=8 if isP else 16;fmt='>ii' if isP else '>qq';rw=4+dsize
 assert orig['rowBytes']==rw;z=(encoded/f['file']).read_bytes();assert sha(z)==f['compressedSHA'];h=parse(z)[1];records=[];stats=collections.Counter()
 for tr in range(h['tableRows']):
  start=tr*f['tileActual'];count=min(f['tileActual'],500-start)
  n,off=struct.unpack_from('>qq',z,h['data']+tr*h['rowBytes']);at=h['data']+h['heapOffset']+off;wire=z[at:at+n];fixed=gzip.decompress(wire);p=np.frombuffer(fixed,dtype='u1').reshape(4,count).T.copy().tobytes() if f['algorithms'][0]=='GZIP_2' else fixed
  want=b''.join(original[orig['data']+i*rw:orig['data']+i*rw+4] for i in range(start,start+count));assert p==want
  n,off=struct.unpack_from('>qq',z,h['data']+tr*h['rowBytes']+16);at=h['data']+h['heapOffset']+off;metaWire=z[at:at+n];meta=gzip.decompress(metaWire)
  assert len(meta)==count*(dsize+16)
  desc=meta[:count*dsize];compressed=meta[count*dsize:];want=b''.join(original[orig['data']+i*rw+4:orig['data']+i*rw+rw] for i in range(start,start+count));assert desc==want
  refs=[]
  for j in range(count):
   nbytes,offset=struct.unpack_from('>qq',compressed,j*16);elements,oldOffset=struct.unpack_from(fmt,desc,j*dsize);assert elements>=0 and nbytes>=0
   if elements==0:
    stats['empty']+=1;assert nbytes==0;raw=b'';kind='empty';wireSHA=sha(b'')
   else:
    assert nbytes>0 and offset>=0 and offset+nbytes<=h['heapBytes']
    pos=h['data']+h['heapOffset']+offset;vwire=z[pos:pos+nbytes];wireSHA=sha(vwire)
    if nbytes==elements*4:raw=vwire;kind='raw'
    else:
     assert nbytes<elements*4;plain=gzip.decompress(vwire);assert len(plain)==elements*4;raw=np.frombuffer(plain,dtype='u1').reshape(4,elements).T.copy().tobytes() if f['algorithms'][1]=='GZIP_2' else plain;kind=f['algorithms'][1].lower().replace('_','')
    target=orig['data']+orig['heapOffset']+oldOffset;assert raw==original[target:target+elements*4],(f['file'],tr,j,kind)
    stats[kind]+=1;stats['wireBytes']+=nbytes;stats['rawBytes']+=elements*4
   refs.append(dict(row=start+j,originalCount=elements,originalOffset=oldOffset,compressedCount=nbytes,compressedOffset=offset,mode=kind,wireSHA=wireSHA,rawSHA=sha(raw)))
  records.append(dict(tile=tr,start=start,rows=count,metadataWireOffset=at,metadataWireBytes=n,metadataWireSHA=sha(metaWire),metadataRawSHA=sha(meta),originalDescSHA=sha(desc),refs=refs))
 rows.append(dict(file=f['file'],sourceSHA=f['compressedSHA'],original=f['original'],originalDescriptorBytes=dsize,stats=dict(stats),tiles=records))
print(json.dumps(rows,separators=(',',':')))
