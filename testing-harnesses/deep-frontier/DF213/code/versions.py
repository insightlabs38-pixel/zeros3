#!/usr/bin/env python3
"""versions.py WORK BIN FILE CONDITION: how many facts later versions of a table need: rows appended as a file, a column added, one dropped, a few rows changed.
Every version is the whole table as its writer (pyarrow, DuckDB, Polars) writes it, in a prefix of its own."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import *
import polars as pl, pyarrow.compute as pc

work, z, src, where = sys.argv[1:5]
os.makedirs(work)
srv = Server(z, work + "/store", 9350)
t = pq.read_table(src)
n = t.num_rows
row = pa.array(range(n))
num = next(f.name for f in t.schema if pa.types.is_floating(f.type) or pa.types.is_integer(f.type))
changed = t.set_column(t.schema.get_field_index(num), num, pc.if_else(pc.equal(row, n // 2), None, t.column(num)))
versions = [("first", t), ("column added", t.append_column("added", pc.multiply(row, 7))), ("column dropped", t.drop_columns([t.column_names[-1]])), ("a value changed", changed), ("rows removed", t.slice(0, n - n // 50))]
writers = {
    "pyarrow": lambda t, p: pq.write_table(t, p, compression="zstd", row_group_size=122880),
    "duckdb": lambda t, p: duckdb.sql("COPY t TO '%s' (FORMAT parquet, COMPRESSION zstd)" % p),
    "polars": lambda t, p: pl.from_arrow(t).write_parquet(p, row_group_size=122880),
}
for w, write in writers.items():
    out = []
    for name, tab in versions:
        d = "%s/%s-%s" % (work, w, name.replace(" ", "-"))
        os.makedirs(d)
        write(tab, d + "/x.parquet")
        put(srv, "lake", os.path.basename(d), d)
        t0 = time.time()
        s = srv.open("s3://lake/" + os.path.basename(d), where)["members"][0]["selected"]
        out.append("%s: %d of %d facts made, %.3f s" % (name, s["facts_made"], s["facts"], time.time() - t0))
    print(w, "|", "; ".join(out))
