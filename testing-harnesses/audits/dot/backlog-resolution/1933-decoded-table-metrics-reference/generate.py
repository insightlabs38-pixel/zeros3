import sys,pathlib,hashlib,struct,json,datetime,random
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True)
raw=pathlib.Path(sys.argv[2]).read_bytes();lines=raw.decode().splitlines()[2000:14000]
rows=[]
for ix,(name,codec,version,mode) in enumerate([("constant-v1","snappy","1.0","constant"),("mixed-v2","zstd","2.0","mixed"),("null-v1","NONE","1.0","null"),("all-null-v2","snappy","2.0","all-null"),("negative-ms-v2","zstd","2.0","negative"),("long-text-v1","snappy","1.0","long")]):
 vals={k:[] for k in ("i32","i64","day","ms","us","flag","text","control_float")}
 for j,l in enumerate(lines[:8192]):
  v=len(l); h=int.from_bytes(hashlib.sha256(l.encode()).digest()[:4],"little")
  if mode=="constant": r=(-7,19000000001,-3,-123456789,-1234500000,True,"source-constant",1.2)
  else:
   r=(v-100,h-2**31,j//1024-4,-1000000000+(j%19)*1000,-1000000000000+j*17,j%2==0,l[:28],float(v))
   if mode=="negative":r=(v-100,h-2**31,-3,-123456789,-1234500000,j%2==0,"negative-date",float(v))
   if mode=="long":r=(v-100,h-2**31,-3,-123456789,-1234500000,True,"x"*600+l[:20],float(v))
   if mode=="all-null" or mode=="null" and j%11==0:r=(None,)*8
  for k,v in zip(vals,r):vals[k].append(v)
 types=[pa.int32(),pa.int64(),pa.date32(),pa.timestamp("ms"),pa.timestamp("us"),pa.bool_(),pa.string(),pa.float32()]
 arr=[pa.array(vals[k],type=t) for k,t in zip(vals,types)]
 tab=pa.Table.from_arrays(arr,names=list(vals))
 p=d/(name+".parquet")
 pq.write_table(tab,p,compression=codec,data_page_version=version,use_dictionary=["text","flag"],row_group_size=1024,data_page_size=8192,write_statistics=False)
 read=pq.read_table(p);assert read.equals(tab)
 meta=pq.ParquetFile(p).metadata
 assert all(meta.row_group(g).column(c).statistics is None for g in range(meta.num_row_groups) for c in range(meta.num_columns))
 expected={}
 for k,data in vals.items():
  if k=="control_float":continue
  v=[x for x in data if x is not None]
  def enc(x):
   if k in ("i32","day"):return struct.pack("<i",x).hex()
   if k in ("i64","us"):return struct.pack("<q",x).hex()
   if k=="ms":return struct.pack("<q",x*1000).hex()
   if k=="flag":return bytes([x]).hex()
   return x.encode().hex()
  expected[k]=dict(nulls=len(data)-len(v),count=len(data),lo=enc(min(v)) if v else None,hi=enc(max(v)) if v else None,exact=k!="text" or mode!="long",single=bool(v) and min(v)==max(v))
 rows.append(dict(name=name,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,expected=expected,mode=mode,pyarrow=pa.__version__,source_sha256=hashlib.sha256(raw).hexdigest()))
 print(name,p.stat().st_size,meta.num_row_groups)
(d/"manifest.json").write_text(json.dumps(rows,indent=2)+"\n")
