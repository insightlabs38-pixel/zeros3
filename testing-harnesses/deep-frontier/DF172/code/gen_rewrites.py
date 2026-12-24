"""Same-writer rewrites of one authentic file (labeled generated): v1 pyarrow defaults (zstd), v2 a column added,
v3 two columns dropped, v4 columns reversed, v5 full row groups reversed, v6 rows of another file appended, v7 the first row group removed.
  gen_rewrites.py SRC.parquet OTHER.parquet OUTDIR [writer]   writer: pyarrow (default) | pyarrow-pi | duckdb"""
import sys, os, pyarrow as pa, pyarrow.parquet as pq, pyarrow.compute as pc
src, other, out = sys.argv[1:4]
writer = sys.argv[4] if len(sys.argv) > 4 else "pyarrow"
t = pq.read_table(src)
RG = 500_000 if writer == "pyarrow-pi" else 1 << 20
def write(tbl, name):
    p = os.path.join(out, name)
    if writer == "duckdb":
        import duckdb
        con = duckdb.connect(); con.register("t", tbl)
        con.sql(f"COPY t TO '{p}' (FORMAT parquet)")
    elif writer == "polars":
        import polars as pl
        pl.from_arrow(tbl).write_parquet(p, row_group_size=RG)
    elif writer == "pyarrow-pi":
        pq.write_table(tbl, p, compression="zstd", row_group_size=RG, data_page_size=64 << 10, write_page_index=True)
    else:
        pq.write_table(tbl, p, compression="zstd", row_group_size=RG)
    print(name, os.path.getsize(p))
write(t, "v1.parquet")
fare, tip = t["fare_amount"], t["tip_amount"]
write(t.append_column("tip_ratio", pc.divide(tip, pc.if_else(pc.equal(fare, 0), 1.0, fare))), "v2-addcol.parquet")
write(t.drop(["store_and_fwd_flag", "Airport_fee"]), "v3-dropcols.parquet")
write(t.select(list(reversed(t.column_names))), "v4-reorder.parquet")
n = t.num_rows; blocks = [t.slice(o, RG) for o in range(0, n, RG)]
full, rest = (blocks[:-1], blocks[-1:]) if n % RG else (blocks, [])
write(pa.concat_tables(list(reversed(full)) + rest), "v5-rgreverse.parquet")   # row group boundaries kept
write(pa.concat_tables(full[1:] + rest), "v7-rgdrop.parquet")                    # the first row group removed
o = pq.read_table(other).cast(t.schema)
write(pa.concat_tables([t, o]), "v6-append.parquet")
