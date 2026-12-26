#!/usr/bin/env python3
"""variants.py OUT FILE...: the rows of authentic files, written again by several writers and layouts, one table (directory) each.
The values are authentic; the layouts are made here."""
import os, sys
import duckdb, polars, pyarrow as pa, pyarrow.compute as pc, pyarrow.parquet as pq


def main(out, files):
    t = [pq.read_table(f) for f in files]
    os.makedirs(out + "/mixed")
    a = t[0].slice(0, 60000)
    n = lambda f: a.schema.get_field_index(f)
    ways = {
        "nostats-snappy": dict(compression="snappy", write_statistics=False, row_group_size=7000),
        "v2-zstd": dict(compression="zstd", data_page_version="2.0", row_group_size=9000, data_page_size=20000),
        "delta-gzip": dict(compression="gzip", use_dictionary=False, row_group_size=8000, column_encoding={
            f.name: "DELTA_BINARY_PACKED" if pa.types.is_integer(f.type) or pa.types.is_timestamp(f.type) or pa.types.is_date(f.type) else
            "DELTA_BYTE_ARRAY" if pa.types.is_string(f.type) or pa.types.is_large_string(f.type) else "BYTE_STREAM_SPLIT" if pa.types.is_floating(f.type) else "PLAIN" for f in a.schema}),
        "dl-brotli": dict(compression="brotli", use_dictionary=False, row_group_size=15000, column_encoding={
            f.name: "DELTA_LENGTH_BYTE_ARRAY" if pa.types.is_string(f.type) or pa.types.is_large_string(f.type) else "PLAIN" for f in a.schema}),
        "lz4": dict(compression="lz4", row_group_size=11000, dictionary_pagesize_limit=2000),
        "none-int96": dict(compression="none", row_group_size=12000, use_deprecated_int96_timestamps=True),
    }
    for name, kw in ways.items():
        pq.write_table(a, "%s/mixed/%s.parquet" % (out, name), **kw)
    b = t[-1].slice(0, 60000)
    p = "%s/mixed/duckdb.parquet" % out
    duckdb.sql("COPY b TO '%s' (FORMAT parquet, COMPRESSION zstd, ROW_GROUP_SIZE 8000)" % p)
    p2 = "%s/mixed/duckdb-v2.parquet" % out
    duckdb.sql("COPY b TO '%s' (FORMAT parquet, COMPRESSION snappy, PARQUET_VERSION v2, ROW_GROUP_SIZE 8000)" % p2)
    polars.from_arrow(b).write_parquet("%s/mixed/polars.parquet" % out, row_group_size=7000)
    # other types of the same values, sorted, with NaN and more nulls
    os.makedirs(out + "/types")
    cols = {}
    for i, f in enumerate(a.schema):
        c = a.column(i).combine_chunks()
        if pa.types.is_timestamp(f.type):
            cols[f.name] = c.cast(pa.timestamp("ms"), safe=False)
            cols[f.name + "_day"] = c.cast(pa.date32(), safe=False)
            cols[f.name + "_utc"] = c.cast(pa.timestamp("us", tz="UTC"))
        elif pa.types.is_float64(f.type):
            cols[f.name] = c.cast(pa.float32())
            cols[f.name + "_dec"] = pc.round(c, 2).cast(pa.decimal128(12, 2), safe=False)
            cols[f.name + "_dec30"] = pc.round(c, 3).cast(pa.decimal128(30, 3), safe=False)
            cols[f.name + "_nan"] = pc.if_else(pc.greater(pc.fill_null(c, 0), 20), float("nan"), c)
        elif pa.types.is_integer(f.type):
            cols[f.name] = c.cast(pa.int32(), safe=False)
            cols[f.name + "_u"] = pc.if_else(pc.greater_equal(pc.fill_null(c, 0), 0), c, None).cast(pa.uint64())
            cols[f.name + "_u32"] = pc.if_else(pc.greater_equal(pc.fill_null(c, 0), 0), pc.multiply(c, 20000000), None).cast(pa.uint32(), safe=False)
            cols[f.name + "_flag"] = pc.equal(c, 1)
        else:
            cols[f.name] = c
    ty = pa.table(cols)
    ty = ty.sort_by(ty.column_names[1])
    for i, kw in enumerate([dict(compression="zstd", row_group_size=5000), dict(compression="snappy", row_group_size=6000, use_dictionary=False, store_decimal_as_integer=True),
                            dict(compression="gzip", row_group_size=9000, data_page_version="2.0", write_statistics=False)]):
        pq.write_table(ty.slice(i * 20000, 20000), "%s/types/%d.parquet" % (out, i), **kw)
    # Hive partitions
    pa.dataset = __import__("pyarrow.dataset").dataset
    h = a.append_column("vendor", a.column(0).cast(pa.string())).append_column("day", a.column(1).cast(pa.date32(), safe=False).cast(pa.string()))
    keep = pc.less(pc.rank(h.column("day").dictionary_encode().combine_chunks().indices, tiebreaker="dense"), 6)
    pq.write_to_dataset(h.filter(keep).drop_columns([a.column_names[0]]), out + "/hive", partition_cols=["vendor", "day"])


main(sys.argv[1], sys.argv[2:])
