import pathlib,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(__file__).parent/"data";src=pathlib.Path("/tmp/zs-resume/studies/1926/data")
rows=[]
families=[("path16","paths-sha16-sorted-v1"),("line32","lines-sha32-null-v1"),("offset8","offsets8-v2")]
variants=[("none-v1","NONE","1.0",1024,False),("snappy-v1","SNAPPY","1.0",1024,False),("zstd-v2","ZSTD","2.0",1024,False),("gzip-v2","GZIP","2.0",1024,False),("zstd-rg2048","ZSTD","2.0",2048,False),("zstd-edit","ZSTD","2.0",1024,True)]
for fam,base in families:
 inp=src/(base+".parquet");t=pq.read_table(inp);assert t.num_columns==1 and pa.types.is_fixed_size_binary(t.schema[0].type)
 width=t.schema[0].type.byte_width
 for suffix,codec,version,rg,edit in variants:
  use=t
  if edit:
   values=t.column(0).to_pylist();i=next(i for i in range(len(values)//2,len(values)) if values[i] is not None)
   b=bytearray(values[i]);b[-1]^=1;values[i]=bytes(b)
   use=pa.Table.from_arrays([pa.array(values,type=t.schema[0].type)],schema=t.schema)
  name=fam+"-"+suffix;p=d/(name+".parquet")
  pq.write_table(use,p,use_dictionary=False,column_encoding="DELTA_BYTE_ARRAY",compression=codec,data_page_version=version,row_group_size=rg,write_statistics=True)
  reread=pq.read_table(p);assert reread.equals(use)
  meta=pq.ParquetFile(p).metadata
  assert all("DELTA_BYTE_ARRAY" in meta.row_group(i).column(0).encodings for i in range(meta.num_row_groups))
  x=p.read_bytes()
  rows.append(dict(Name=name,Family=fam,Width=width,Bytes=len(x),SHA256=hashlib.sha256(x).hexdigest(),rows=len(use),codec=codec,version=version,row_group=rg,edited=edit,source_sha256=hashlib.sha256(inp.read_bytes()).hexdigest(),logical_sha256=hashlib.sha256(b"".join(b"\0" if v is None else b"\1"+v for v in use.column(0).to_pylist())).hexdigest()))
(d/"manifest.json").write_text(json.dumps(rows,indent=2)+"\n")
print("actual Arrow",pa.__version__,"variant files",len(rows))
