"""Actual Arrow25 Parquet CDC producer and exact physical page identity economics."""
import pathlib,sys,hashlib,json,collections,re
import pyarrow as pa,pyarrow.parquet as pq
from fastparquet import cencoding
sha=lambda x:hashlib.sha256(x).hexdigest()
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()
assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=source.decode().splitlines()
# Actual contiguous engine lines, inserted/deleted rows are actual held-out source lines.
base=lines[120000:152768];extra=lines[200000:200113]
variants={'base':base,'insert':base[:1000]+extra+base[1000:],'delete':base[:1000]+base[1113:],
          'sparse':base[:]}
for i in range(16):variants['sparse'][300+i*1900]=lines[209000+i]
def table(rows):
 return pa.table({'line':pa.array(rows),'token':pa.array([next(iter(re.findall(r'\w+',x)),None) for x in rows],type=pa.string()),'length':pa.array([len(x.encode()) for x in rows],type=pa.int32()),'line_digest':pa.array([hashlib.sha256(x.encode()).digest()[:8] for x in rows],type=pa.binary(8))})
tables={k:table(v)for k,v in variants.items()}
def parse(path):
 raw=path.read_bytes(); footer=raw[-8-int.from_bytes(raw[-8:-4],'little'):-8];assert raw[:4]==raw[-4:]==b'PAR1'
 meta=cencoding.ThriftObject.from_buffer(footer,'FileMetaData')
 rows=[]
 for g,rg in enumerate(meta.row_groups):
  for c,cc in enumerate(rg.columns):
   cm=cc.meta_data;start=cm.dictionary_page_offset if cm.dictionary_page_offset is not None else cm.data_page_offset
   ix=cencoding.ThriftObject.from_buffer(raw[cc.offset_index_offset:cc.offset_index_offset+cc.offset_index_length],'OffsetIndex').page_locations
   assert ix and ix[0].first_row_index==0
   # Verify physical tiling and actual page bytes independently of index claims.
   if cm.dictionary_page_offset is not None:
    d=raw[start:cm.data_page_offset];h=cencoding.ThriftObject.from_buffer(d,'PageHeader');hb=h.to_bytes();assert h.type==2 and d.startswith(hb) and len(d)==len(hb)+h.compressed_page_size
    rows.append(dict(group=g,col=c,kind='dictionary',lo=0,hi=rg.num_rows,offset=start,length=len(d),sha=sha(d),payload_sha=sha(d[len(hb):]),payload_len=len(d)-len(hb)))
   cursor=cm.data_page_offset
   for j,x in enumerate(ix):
    end=ix[j+1].first_row_index if j+1<len(ix)else rg.num_rows
    assert x.offset==cursor and end>x.first_row_index
    page=raw[x.offset:x.offset+x.compressed_page_size];h=cencoding.ThriftObject.from_buffer(page,'PageHeader');hb=h.to_bytes()
    assert h.type==3 and page.startswith(hb) and len(page)==len(hb)+h.compressed_page_size
    assert h.data_page_header_v2.num_rows==end-x.first_row_index
    rows.append(dict(group=g,col=c,kind='data',lo=x.first_row_index,hi=end,offset=x.offset,length=len(page),sha=sha(page),payload_sha=sha(page[len(hb):]),payload_len=len(page)-len(hb)))
    cursor+=len(page)
   assert cursor==start+cm.total_compressed_size
 return dict(file=path.name,sha=sha(raw),bytes=len(raw),footer=len(footer),pages=rows)
def run(directory):
 directory.mkdir(parents=True,exist_ok=True)
 report=[];allfiles=[]
 for group in (32768,8192):
  for dictionary in (False,['token']):
   for mode,cdc in [('fixed',False),('cdc0',{'min_chunk_size':16384,'max_chunk_size':65536,'norm_level':0}),('cdc2',{'min_chunk_size':16384,'max_chunk_size':65536,'norm_level':2})]:
    versions={}
    for var,t in tables.items():
     name=f"{group}-{'dict' if dictionary else 'plain'}-{mode}-{var}.parquet";path=directory/name
     pq.write_table(t,path,row_group_size=group,use_dictionary=dictionary,compression='snappy',data_page_version='2.0',data_page_size=32768,write_batch_size=128,write_page_index=True,use_content_defined_chunking=cdc)
     assert pq.ParquetFile(path).read().equals(t)
     versions[var]=parse(path); allfiles.append(dict(group=group,dictionary=bool(dictionary),mode=mode,version=var,**versions[var]))
    b=versions['base'];stock={p['sha']:p['length']for p in b['pages']};stock_payload={p['payload_sha']:p['payload_len']for p in b['pages']}
    summary={}
    for var,v in versions.items():
     data=sum(p['length']for p in v['pages']);matched=sum(p['length']for p in v['pages']if p['sha']in stock);mp=sum(p['payload_len']for p in v['pages']if p['payload_sha']in stock_payload)
     summary[var]=dict(file_bytes=v['bytes'],page_bytes=data,metadata_other=v['bytes']-data,reused_page_wire=matched,reused_page_payload=mp,page_count=len(v['pages']))
    unique={p['sha']:p['length']for v in versions.values()for p in v['pages']};total=sum(v['bytes']for v in versions.values())
    report.append(dict(group=group,dictionary=bool(dictionary),mode=mode,summary=summary,all_file_bytes=total,unique_page_wire=sum(unique.values()),metadata_other=sum(x['metadata_other']for x in summary.values()),unique_pages=len(unique)))
 return dict(version=pa.__version__,source_sha=sha(source),layouts=report,files=allfiles)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
