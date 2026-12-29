"""Actual NOAA long-held station values and real DataFusion 56 Parquet ALP production."""
import pathlib,sys,json,calendar,datetime,hashlib,struct
import datafusion,pyarrow as pa,pyarrow.parquet as pq
from datafusion import SessionContext,SessionConfig
from fastparquet import cencoding
sha=lambda v:hashlib.sha256(v).hexdigest()
fields={"TMAX":10,"TMIN":10,"PRCP":10,"AWND":10,"SNOW":1,"SNWD":1}
def input_table(directory):
 rows=[];pins=[];counts={}
 for p in sorted(directory.glob("*.dly")):
  raw=p.read_bytes();pins.append(dict(file=p.name,size=len(raw),sha=sha(raw)));data={}
  for line in raw.splitlines():
   assert len(line)==269 and line[:11].decode()==p.stem
   yr,mo,kind=int(line[11:15]),int(line[15:17]),line[17:21].decode()
   if yr>2025 or kind not in fields:continue
   for day in range(1,calendar.monthrange(yr,mo)[1]+1):
    dayrec=line[21+8*(day-1):21+8*day];v=int(dayrec[:5])
    # Preserve correct source quality semantics, no filling missing or flagged data.
    if v==-9999 or dayrec[6:7]!=b' ':continue
    key=(yr,mo,day);r=data.setdefault(key,{})
    assert kind not in r
    r[kind]=v/fields[kind]
  for k,r in sorted(data.items()):rows.append((p.stem,k,r))
  counts[p.stem]=len(data)
 assert len(pins)==3
 names=list(fields)+["TMAX32","AWND32"]
 t=pa.table({k:pa.array([r[2].get(k[:-2]if k.endswith('32') else k)for r in rows],type=pa.float32()if k.endswith('32')else pa.float64())for k in names})
 dates=sha(json.dumps([(s,k)for s,k,r in rows],separators=(',',':')).encode())
 return t,pins,counts,dates
def exact(t):
 out={}
 for k,c in zip(t.column_names,t.columns):
  vals=c.to_pylist();fmt='<f' if pa.types.is_float32(c.type)else '<d'
  h=hashlib.sha256()
  for x in vals:
   h.update(b'\0' if x is None else b'\1'+struct.pack(fmt,x))
  out[k]=dict(rows=len(vals),nulls=c.null_count,bits=h.hexdigest(),type=str(c.type))
 return out
def physical(path):
 raw=path.read_bytes();footer=raw[-8-int.from_bytes(raw[-8:-4],'little'):-8];assert raw[:4]==raw[-4:]==b'PAR1'
 m=cencoding.ThriftObject.from_buffer(footer,'FileMetaData');enc={};pages=[]
 for g,rg in enumerate(m.row_groups):
  for c,cc in enumerate(rg.columns):
   cm=cc.meta_data;assert cm.dictionary_page_offset is None
   ix=cencoding.ThriftObject.from_buffer(raw[cc.offset_index_offset:cc.offset_index_offset+cc.offset_index_length],'OffsetIndex').page_locations
   assert ix and ix[0].first_row_index==0
   cursor=cm.data_page_offset
   for j,x in enumerate(ix):
    end=ix[j+1].first_row_index if j+1<len(ix)else rg.num_rows
    assert x.offset==cursor and end>x.first_row_index
    page=raw[x.offset:x.offset+x.compressed_page_size];h=cencoding.ThriftObject.from_buffer(page,'PageHeader');hb=h.to_bytes()
    assert h.type==0 and page.startswith(hb) and len(page)==len(hb)+h.compressed_page_size
    encoding=int(h.data_page_header.encoding)
    assert h.data_page_header.num_values==end-x.first_row_index
    enc[str(encoding)]=enc.get(str(encoding),0)+1
    pages.append(dict(g=g,c=c,start=x.first_row_index,end=end,offset=x.offset,length=len(page),body=len(page)-len(hb),encoding=encoding,sha=sha(page)))
    cursor+=len(page)
   assert cursor==cm.data_page_offset+cm.total_compressed_size
 return dict(file=path.name,bytes=len(raw),sha=sha(raw),page_encoding=enc,pages=pages,metadata_other=len(raw)-sum(p['length']for p in pages))
def run(src,output):
 t,pins,counts,dates=input_table(src);expected=exact(t);results=[]
 for group in (32768,65536):
  for enc,codec in (("plain","uncompressed"),("plain","zstd(3)"),("byte_stream_split","zstd(3)"),("alp","uncompressed"),("alp","zstd(3)")):
   ctx=SessionContext(SessionConfig().with_target_partitions(1));ctx.register_record_batches("weather",[t.to_batches(max_chunksize=4096)])
   p=output/f'{group}-{enc}-{codec}.parquet'
   opts={'max_row_group_size':str(group),'writer_version':'1.0','dictionary_enabled':'false','data_pagesize_limit':'65536','data_page_row_count_limit':'8192','compression':codec,'encoding':enc,'write_batch_size':'1024','allow_single_file_parallelism':'false','statistics_enabled':'page'}
   sql="COPY (SELECT * FROM weather) TO '"+str(p)+"' STORED AS PARQUET OPTIONS ("+", ".join("'format."+k+"' '"+v+"'"for k,v in opts.items())+")"
   v=ctx.sql(sql).collect()[0].column(0)[0].as_py();assert v==t.num_rows
   got=pa.Table.from_batches(ctx.read_parquet(str(p)).collect());assert exact(got)==expected
   if enc!="alp":assert exact(pq.read_table(p))==expected
   x=physical(p);assert set(x['page_encoding'])=={str({"plain":0,"byte_stream_split":9,"alp":10}[enc])}
   results.append(dict(group=group,encoding=enc,codec=codec,**x))
 return dict(datafusion=datafusion.__version__,pyarrow=pa.__version__,pins=pins,station_rows=counts,date_order_sha=dates,semantic=expected,rows=t.num_rows,files=results)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2])),sort_keys=True,separators=(',',':')))
