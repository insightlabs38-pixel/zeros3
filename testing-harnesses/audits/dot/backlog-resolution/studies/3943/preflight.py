import datafusion,pyarrow as pa,pyarrow.parquet as pq,pathlib,sys
from datafusion import SessionContext,SessionConfig
ctx=SessionContext(SessionConfig().with_target_partitions(1))
table=pa.table({'a':pa.array([1,2,3,4]),'b':pa.array(['aaa','bbb','ccc','ddd'])})
ctx.register_record_batches("rows", [table.to_batches()])
p=pathlib.Path(sys.argv[1])/'preflight.parquet'
opts={'max_row_group_size':'2','writer_version':'2.0','dictionary_enabled':'false','data_pagesize_limit':'32768','compression':'snappy','write_batch_size':'128','content_defined_chunking.enabled':'true','content_defined_chunking.min_chunk_size':'16384','content_defined_chunking.max_chunk_size':'65536','content_defined_chunking.norm_level':'2','allow_single_file_parallelism':'false'}
sql="COPY (SELECT * FROM rows) TO '"+str(p)+"' STORED AS PARQUET OPTIONS ("+", ".join("'format."+k+"' '"+v+"'"for k,v in opts.items())+")"
print(datafusion.__version__,pa.__version__);print(sql)
print(ctx.sql(sql).collect());print(pq.ParquetFile(p).metadata);assert pq.read_table(p).equals(table)
