"""One authentic table by several writers, small: gen.py SRC OUT"""
import sys, pyarrow as pa, pyarrow.parquet as pq, polars as pl, duckdb, pandas as pd
src, out = sys.argv[1:3]; t = pq.read_table(src).slice(0, 700_000)
pq.write_table(t, out + "/pa-pi.parquet", compression="zstd", row_group_size=250_000, write_page_index=True, data_page_size=64 << 10, sorting_columns=[pq.SortingColumn(1), pq.SortingColumn(0)])
pq.write_table(t, out + "/pa-plain.parquet", use_dictionary=False, compression="snappy", row_group_size=300_000, data_page_version="2.0")
pq.write_table(t, out + "/pa-bloom.parquet", row_group_size=350_000, bloom_filter_options={"PULocationID": {"ndv": 300, "fpp": 0.05}} ) if "bloom_filter_options" in pq.write_table.__doc__ else None
pl.from_arrow(t).write_parquet(out + "/polars.parquet", row_group_size=200_000)
duckdb.connect().register("t", t).sql(f"copy t to '{out}/duck.parquet' (format parquet)")
n = 60_000; ids = list(range(n))
nest = pa.table({"id": ids, "tags": [[str(i % 7)] * (i % 4) for i in ids], "s": [{"a": i, "b": {"c": str(i)}} for i in ids], "when": pa.array(ids, pa.timestamp("us", "America/New_York")), "cat": pa.array([str(i % 9) for i in ids]).dictionary_encode(), "big": pa.array(["x%d" % i for i in ids], pa.large_string())})
pq.write_table(nest, out + "/nested.parquet", row_group_size=25_000, write_page_index=True)
df = t.slice(0, 50_000).to_pandas(); df.index = pd.RangeIndex(5, 50_005, name="r"); df.set_index("tpep_pickup_datetime", drop=True).to_parquet(out + "/pandas.parquet")
