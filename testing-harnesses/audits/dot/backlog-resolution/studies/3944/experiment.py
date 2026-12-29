"""Actual Apache DataFusion 56 Rust Parquet writer with independently verified PyArrow reader."""
import pathlib,sys,json,hashlib
import datafusion,pyarrow as pa,pyarrow.parquet as pq
from datafusion import SessionContext,SessionConfig
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3912'))
from experiment import tables,parse
def run(directory):
 rec=[];summary=[]
 for group in (8192,32768):
  for dictionary in ("token",):
   for mode in ('fixed','cdc0','cdc2'):
    versions={}
    for ver,t in tables.items():
     p=directory/f'{group}-{dictionary}-{mode}-{ver}.parquet'
     ctx=SessionContext(SessionConfig().with_target_partitions(1))
     ctx.register_record_batches("rows",[t.to_batches(max_chunksize=2048)])
     opts={'max_row_group_size':str(group),'writer_version':'2.0','dictionary_enabled':'false','dictionary_enabled::token':'true','data_pagesize_limit':'32768','compression':'snappy','write_batch_size':'128','allow_single_file_parallelism':'false','statistics_enabled':'page','content_defined_chunking.enabled':str(mode!='fixed').lower(),'content_defined_chunking.min_chunk_size':'16384','content_defined_chunking.max_chunk_size':'65536','content_defined_chunking.norm_level':'2' if mode=='cdc2' else '0'}
     sql="COPY (SELECT * FROM rows) TO '"+str(p)+"' STORED AS PARQUET OPTIONS ("+", ".join("'format."+k+"' '"+v+"'"for k,v in opts.items())+")"
     count=ctx.sql(sql).collect()[0].column(0)[0].as_py();assert count==t.num_rows
     actual=pq.ParquetFile(p);assert actual.read().to_pylist()==t.to_pylist()
     assert actual.metadata.created_by.startswith("datafusion version 56")
     f=parse(p);assert {x["col"] for x in f["pages"] if x["kind"]=="dictionary"}=={1};versions[ver]=f
     rg=[actual.metadata.row_group(i).num_rows for i in range(actual.metadata.num_row_groups)]
     assert sum(rg)==t.num_rows and max(rg)<=group
     rec.append(dict(group=group,dictionary=dictionary,mode=mode,version=ver,row_groups=rg,**f))
    base=versions['base'];prior={p['sha'] for p in base['pages']}
    unique={p['sha']:p['length']for f in versions.values()for p in f['pages']}
    meta=sum(f['bytes']-sum(p['length']for p in f['pages'])for f in versions.values())
    summary.append(dict(group=group,dictionary=dictionary,mode=mode,unique_wire_metadata=sum(unique.values())+meta,unique_pages=len(unique),all_file_bytes=sum(f['bytes']for f in versions.values()), per_version={k:dict(page_bytes=sum(p['length']for p in f['pages']),prior_bytes=sum(p['length']for p in f['pages']if p['sha']in prior),page_count=len(f['pages']),file_bytes=f['bytes'])for k,f in versions.items()}))
 return dict(datafusion=datafusion.__version__,pyarrow=pa.__version__,summary=summary,files=rec)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
