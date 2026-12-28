import zlib,csv,pathlib,sys,json,struct,hashlib,numpy as np,zstandard,fastparquet
from fastparquet import parquet_thrift as t
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
# Reuse exact independently pinned actual numeric inputs and encoder reference.
s=pathlib.Path('studies/3175/actual-alp-model.py').read_text();exec(s[s.index('pins='):s.index('zc=zstandard.ZstdCompressor')].replace("root=pathlib.Path(sys.argv[1]);","",1))
zc=zstandard.ZstdCompressor(level=3)
def U(v):
 b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return b
def defstream(valid):
 b=bytearray();i=0
 while i<len(valid):
  j=i+1
  while j<len(valid) and valid[j]==valid[i]:j+=1
  b+=U((j-i)*2)+bytes([int(valid[i])]);i=j
 return struct.pack('<I',len(b))+b
def write(name,cols,rgsize):
 n=len(cols[0][1]);assert all(len(v)==n for _,v,_,_,_ in cols);schema=[t.SchemaElement(name=b'schema',num_children=len(cols),i32=True)]
 for k,v,w,mode,vs in cols:schema.append(t.SchemaElement(name=k.encode(),type=4 if w==4 else 5,repetition_type=1,i32=True))
 buf=bytearray(b'PAR1');groups=[];oracles=[]
 for a in range(0,n,rgsize):
  end=min(n,a+rgsize);chunks=[];total_unc=0;grouporacle=[]
  for ci,(k,v,w,mode,vs) in enumerate(cols):
   chunk_start=len(buf);unc=0;page_count=0;pgrows=[]
   step=193 if ci%2 else 257
   for first in range(a,end,step):
    stop=min(first+step,end);vals=np.asarray(v[first:stop],dtype='<f'+str(w));valid=np.array([(j+11*ci)%37!=0 for j in range(first,stop)],dtype=bool)
    raw=vals[valid].tobytes();levels=defstream(valid)
    if mode=='alp':z,_=encode(vals[valid],vs);body=levels+z;payload=body;enc=10;codec=0
    else:body=levels+raw;payload=zc.compress(body);enc=0;codec=6
    crc=zlib.crc32(payload);crc=crc-(1<<32) if crc>=1<<31 else crc
    hdr=bytes(t.PageHeader(crc=crc,type=0,uncompressed_page_size=len(body),compressed_page_size=len(payload),data_page_header=t.DataPageHeader(num_values=stop-first,encoding=enc,definition_level_encoding=3,repetition_level_encoding=3,i32=1),i32=1).to_bytes())
    off=len(buf);buf+=hdr+payload;unc+=len(hdr)+len(body);page_count+=1
    pgrows.append(dict(offset=off,payload=off+len(hdr),end=len(buf),rows=stop-first,nonnull=int(valid.sum()),raw_sha=hashlib.sha256(raw).hexdigest(),valid_sha=hashlib.sha256(valid.astype('u1').tobytes()).hexdigest(),mode=mode,width=w))
   comp=len(buf)-chunk_start;total_unc+=unc
   md=t.ColumnMetaData(type=4 if w==4 else 5,encodings=[enc,3],path_in_schema=[k.encode()],codec=codec,num_values=end-a,total_uncompressed_size=unc,total_compressed_size=comp,data_page_offset=chunk_start,i32list=[1,4])
   chunks.append(t.ColumnChunk(file_offset=chunk_start,meta_data=md));grouporacle.append(dict(column=ci,name=k,pages=pgrows))
  groups.append(t.RowGroup(columns=chunks,total_byte_size=total_unc,num_rows=end-a));oracles.append(dict(group=len(groups)-1,rows=end-a,columns=grouporacle))
 foot=bytes(t.FileMetaData(version=1,schema=schema,num_rows=n,row_groups=groups,created_by=b'ZeroS3 controlled ALP format holdout (fastparquet Thrift framing)',i32list=[1]).to_bytes())
 buf+=foot+struct.pack('<I',len(foot))+b'PAR1';p=out/name;p.write_bytes(buf)
 return dict(file=name,bytes=len(buf),sha=hashlib.sha256(buf).hexdigest(),rows=n,groups=oracles)
lat,lon=sources['airports/latitude'],sources['airports/longitude'];assert len(lat)==len(lon)
weather=[sources['weather/'+k] for k in ['temp_max','temp_min','wind','precipitation']];n=len(weather[0]);assert all(len(x)==n for x in weather)
outrows=[write('airport-unique.parquet',[('lat',lat,8,'alp',32),('lon',lon,8,'alp',128)],1024),
 write('airport-mixed.parquet',[('lat_alp',lat,8,'alp',64),('lon_plain',lon,8,'plain',128),('lat_plain',lat,8,'plain',64)],1500),
 write('weather-mixed.parquet',[('max',weather[0],4,'alp',32),('min',weather[1],4,'alp',64),('wind',weather[2],8,'plain',128),('rain',weather[3],8,'alp',128)],512)]
print(json.dumps(dict(fastparquet=fastparquet.__version__,sources=outrows,note='Actual public numeric inputs and controlled internal ALP encoder; fastparquet real Thrift writer, artificial nulls and page boundaries explicitly controlled. Not independent external ALP encoder.'),indent=2))
