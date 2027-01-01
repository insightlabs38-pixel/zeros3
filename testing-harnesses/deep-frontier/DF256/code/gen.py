import duckdb,sys,pyarrow.parquet as pq,glob,os
d=sys.argv[1]
c=duckdb.connect()
try:
    c.execute("INSTALL tpch; LOAD tpch;")
    c.execute("CALL dbgen(sf=0.2)")
    for t in ['lineitem','orders','customer','part','partsupp','supplier','nation','region']:
        k={'lineitem':'l_orderkey,l_linenumber','orders':'o_orderkey','customer':'c_custkey','part':'p_partkey','partsupp':'ps_partkey,ps_suppkey','supplier':'s_suppkey','nation':'n_nationkey','region':'r_regionkey'}[t]
        c.execute(f"COPY (SELECT * FROM {t} ORDER BY {k}) TO '{d}/tpch/{t}.parquet' (FORMAT parquet, COMPRESSION zstd, ROW_GROUP_SIZE 122880)")
except Exception as e: print("tpch",e)
for f in sorted(glob.glob(d+'/*/*.parquet')):
    m=pq.ParquetFile(f); md=m.metadata
    print(os.path.basename(f),md.num_rows,md.num_row_groups,md.num_columns,md.created_by,md.row_group(0).column(0).compression,md.row_group(0).column(1).encodings)
