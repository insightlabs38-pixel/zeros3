import pathlib,sys,csv,hashlib,json,struct,ctypes,base64
import pyarrow as pa,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'
rows=list(csv.DictReader(src.open()))
# Real source fields; deterministic numerical ID and fixed-width representations.
table=pa.table({'id':pa.array(range(len(rows)),type=pa.int32()),'id64':pa.array([i*1000003 for i in range(len(rows))],type=pa.int64()),'latitude':pa.array([float(x['latitude']) if i%37 else None for i,x in enumerate(rows)],type=pa.float64()),'longitude32':pa.array([float(x['longitude']) for x in rows],type=pa.float32()),'iata':pa.array([x['iata'] for x in rows]),'name':pa.array([x['name'].encode() if i%17 else None for i,x in enumerate(rows)],type=pa.binary()),'fixed':pa.array([hashlib.sha256(x['iata'].encode()).digest()[:8] for x in rows],type=pa.binary(8))})
s=pathlib.Path('studies/3246/project.py').read_text();exec(s[:s.index('base=pathlib.Path(sys.argv[1])')])
lib=ctypes.CDLL('libxxhash.so.0');lib.XXH64.argtypes=[ctypes.c_void_p,ctypes.c_size_t,ctypes.c_uint64];lib.XXH64.restype=ctypes.c_uint64
salts=(0x47b6137b,0x44974d91,0x8824ad5b,0xa2b7289d,0x705495c7,0x2df1424b,0x9efc4947,0x5c6bfb31)
def phys(name,x):
 if name=='id':return struct.pack('<i',x)
 if name=='id64':return struct.pack('<q',x)
 if name=='latitude':return struct.pack('<d',x)
 if name=='longitude32':return struct.pack('<f',x)
 if name=='iata':return x.encode()
 return x
out=[]; allqueries=[]
for codec in ('zstd','gzip'):
 p=root/f'airport-{codec}.parquet'
 pq.write_table(table,p,row_group_size=1024,data_page_size=4096,write_batch_size=256,use_dictionary=True,compression=codec,data_page_version='2.0',write_page_checksum=True,write_page_index=True,bloom_filter_options={x:{'ndv':1024,'fpp':0.02} for x in table.column_names})
 f=pq.ParquetFile(p,page_checksum_verification=True);assert f.read().equals(table)
 b=p.read_bytes();r=Reader(b,len(b)-8-struct.unpack_from('<I',b,len(b)-8)[0]);ft=r.st();qcount=present=absent=fps=bfcount=bitsum=0
 for gi,g in enumerate(val(ft,4)[1]):
  rg=f.read_row_group(gi)
  for ci,c in enumerate(val(g,1)[1]):
   md=val(c,3)
   if 14 not in md:continue
   off=val(md,14);rh=Reader(b,off);hh=rh.st();n=val(hh,1);bits=b[rh.at:rh.at+n]
   assert n>=32 and n%32==0 and len(bits)==n
   assert val(md,15) == n+rh.at-off if 15 in md else True
   name=rg.column_names[ci];vals=sorted({phys(name,x) for x in rg.column(ci).to_pylist() if x is not None})
   non=[hashlib.sha256(f'{gi}:{ci}:{j}'.encode()).digest()[:len(vals[0])]for j in range(257)]
   non=[x for x in non if x not in vals]
   qs=[]
   for raw in vals+non+vals[:8]:
    hv=lib.XXH64(raw,len(raw),0);bl=((hv>>32)*(n//32))>>32;w=struct.unpack_from('<8I',bits,bl*32);v=hv&0xffffffff
    may=all(a&(1<<(((v*z)&0xffffffff)>>27))for a,z in zip(w,salts));assert raw not in vals or may,(name,raw)
    qs.append(dict(raw_b64=base64.b64encode(raw).decode(),hash=f'{hv:016x}',block=bl,may=may))
   qcount+=len(qs);present+=len(vals)+min(8,len(vals));absent+=len(non);fps+=sum(q['may'] for q in qs[len(vals):len(vals)+len(non)]);bfcount+=1;bitsum+=n
   allqueries.append(dict(file=p.name,sha=sha(b),group=gi,column=ci,name=name,offset=off,header_bytes=rh.at-off,bitset_bytes=n,declared_length=val(md,15)if 15 in md else None,header_sha=sha(b[off:rh.at]),queries=qs))
 out.append(dict(file=p.name,sha=sha(b),bytes=len(b),rows=table.num_rows,groups=f.metadata.num_row_groups,filters=bfcount,total_bitset=bitsum,queries=qcount,present=present,absent=absent,false_positive=fps,codec=codec,producer=pa.__version__))
qfile=root/'queries.json';qfile.write_text(json.dumps(allqueries,separators=(',',':'))+'\n')
print(json.dumps(dict(files=out,query_manifest_sha=sha(qfile.read_bytes()),query_manifest_bytes=qfile.stat().st_size),indent=2))
