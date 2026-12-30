import pathlib,sys,json,hashlib,struct,gzip,numpy as np,collections
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
base=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4286/out/result.json').read_text());original=(base/'q-derived.fits').read_bytes();orig=parse(original)[1];rows=[]
for f in mf:
 if f['status']!='compressed':continue
 assert f['original']=='q-derived.fits';z=(encoded/f['file']).read_bytes();assert sha(z)==f['compressedSHA'];h=parse(z)[1]
 records=[];fixedCount=0;values=0;empty=0;wireBytes=0
 for tr in range(h['tableRows']):
  start=tr*f['tileActual'];count=min(f['tileActual'],500-start)
  n,off=struct.unpack_from('>qq',z,h['data']+tr*h['rowBytes']);at=h['data']+h['heapOffset']+off;wire=z[at:at+n];fixed=gzip.decompress(wire);p=np.frombuffer(fixed,dtype='u1').reshape(4,count).T.copy().tobytes()
  want=b''.join(original[orig['data']+i*20:orig['data']+i*20+4] for i in range(start,start+count));assert p==want;fixedCount+=count
  n,off=struct.unpack_from('>qq',z,h['data']+tr*h['rowBytes']+16);at=h['data']+h['heapOffset']+off;metaWire=z[at:at+n];meta=gzip.decompress(metaWire)
  assert len(meta)==count*32
  desc=meta[:count*16];compressed=meta[count*16:];want=b''.join(original[orig['data']+i*20+4:orig['data']+i*20+20] for i in range(start,start+count));assert desc==want
  refs=[]
  for j in range(count):
   bytesN,offset=struct.unpack_from('>qq',compressed,j*16);elements,oldOffset=struct.unpack_from('>qq',desc,j*16);assert elements>=0 and bytesN>=0
   if elements==0:
    empty+=1;assert bytesN==0;raw=b''
   else:
    assert bytesN>0 and offset>=0 and offset+bytesN<=h['heapBytes']
    pos=h['data']+h['heapOffset']+offset;vwire=z[pos:pos+bytesN];assert bytesN==elements*4 # observed actual short-array raw fallback, not generic inference
    raw=vwire
    origAt=orig['data']+orig['heapOffset']+oldOffset;assert raw==original[origAt:origAt+elements*4];wireBytes+=bytesN;values+=elements
   refs.append(dict(row=start+j,originalCount=elements,originalOffset=oldOffset,compressedCount=bytesN,compressedOffset=offset,rawSHA=sha(raw)))
  records.append(dict(tile=tr,start=start,rows=count,metadataWireOffset=at,metadataWireBytes=n,metadataWireSHA=sha(metaWire),metadataRawSHA=sha(meta),originalDescSHA=sha(desc),descriptorOrder='original-then-compressed',refs=refs))
 rows.append(dict(file=f['file'],sourceSHA=f['compressedSHA'],fixedRows=fixedCount,variableRows=sum(len(t['refs']) for t in records),elements=values,empty=empty,wireBytes=wireBytes,tiles=records))
print(json.dumps(rows,separators=(',',':')))
