"""testdata/df172/pa_index.parquet: page and column indexes, Bloom filter, nested and Arrow-only types (pyarrow 27)."""
import sys, pyarrow as pa, pyarrow.parquet as pq
n = 6000; ids = list(range(n))
t = pa.table({"id": ids, "tags": [[str(i % 7)] * (i % 4) for i in ids], "s": [{"a": i * 7919 % 10007, "b": str(i % 100)} for i in ids],
              "when": pa.array(ids, pa.timestamp("us", "America/New_York")), "big": pa.array(["x%d" % (i % 500) for i in ids], pa.large_string())})
pq.write_table(t, sys.argv[1], row_group_size=2500, data_page_size=2048, write_page_index=True, write_batch_size=256, sorting_columns=[pq.SortingColumn(0)],
               bloom_filter_options={"id": True})
m = pq.ParquetFile(sys.argv[1]).metadata; print(m.num_row_groups, m.row_group(0).column(0).has_offset_index)
