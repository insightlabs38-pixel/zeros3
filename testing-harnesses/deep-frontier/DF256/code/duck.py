import duckdb,time,sys
d=sys.argv[1]
for th in (1,4):
    c=duckdb.connect(); c.execute(f'SET threads={th}'); c.execute('SET parquet_metadata_cache=false')
    for n,q in (('q6',f"SELECT sum(l_extendedprice*l_discount) FROM '{d}/tpch/lineitem.parquet' WHERE l_shipdate >= DATE '1994-01-01' AND l_shipdate < DATE '1995-01-01' AND l_discount BETWEEN .05 AND .07 AND l_quantity < 24"),
                ('19 columns of trips, a hash of each row',f"SELECT bit_xor(hash(t)) FROM '{d}/taxi/yellow_tripdata_2024-01.parquet' t"),('19 columns, max of each',"SELECT "+','.join(f'max("{x[0]}")' for x in c.execute(f"DESCRIBE SELECT * FROM '{d}/taxi/yellow_tripdata_2024-01.parquet'").fetchall())+f" FROM '{d}/taxi/yellow_tripdata_2024-01.parquet'")):
        t=[]
        for _ in range(7): a=time.perf_counter(); c.execute(q).fetchall(); t.append(time.perf_counter()-a)
        print(f'DuckDB {duckdb.__version__}, {th} threads, {n}: median {sorted(t)[3]*1e3:.1f} ms')
