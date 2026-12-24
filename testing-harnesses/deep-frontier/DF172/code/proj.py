"""Projections made by `zeros3 dataset columns`, read by four independent readers against the source.
  proj.py ARM PORT FILE... ; each column alone, a pair, the first/last row group. Also counts new bytes."""
import sys, os, json, subprocess, time
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.fs as pafs, duckdb, polars as pl, datafusion as df
import z
arm, port, files = sys.argv[1], int(sys.argv[2]), sys.argv[3:]
store = f"{z.WORK}/stores/proj-{arm}-{port}"; subprocess.run(["rm", "-rf", store]); os.makedirs(store); ep = f"http://127.0.0.1:{port}"
p = z.serve(arm, store, port); z.ok(z.signed("PUT", ep + "/b")); tmp = f"{z.WORK}/tmp-{port}"; os.makedirs(tmp, exist_ok=True)
n = checked = view = reused = 0; t0 = time.time(); made = 0
def mk(src, dst, *a):
    global made
    t = time.time(); r = z.run("cand", "dataset", "columns", "-endpoint", ep, *a, f"s3://b/{src}", f"s3://b/{dst}"); made += time.time() - t
    if r.returncode: raise SystemExit((src, a, r.stderr))
    return json.loads(r.stdout)
for f in files:
    k = os.path.basename(f); z.put(ep, "b/" + k, open(f, "rb").read()); F = pq.ParquetFile(f); names = F.schema_arrow.names; full = pq.read_table(f)
    ng = F.num_row_groups; jobs = [([c], None) for c in names] + [([names[-1], names[0]], None), (names[:3], [ng - 1]), (names, [0])]
    for cols, g in jobs:
        a = [] if cols == names else ["-columns", ",".join(cols)]
        if g is not None: a += ["-row-groups", ",".join(map(str, g))]
        r = mk(k, "v.parquet", *a); n += 1; view += r["bytes"]; reused += r["reused_bytes"]
        v = f"{tmp}/v.parquet"; open(v, "wb").write(z.get(ep, "b/v.parquet"))
        want = (F.read_row_groups(g) if g is not None else full).select([c for c in names if c in cols])
        got = pq.read_table(v)
        assert got.schema.equals(want.schema) and got.equals(want), (k, cols, g, got.schema, want.schema)
        pq.ParquetFile(v).metadata.row_group(0)
        c = duckdb.connect(); L = ", ".join(f'"{x}"' for x in want.column_names)
        if g is None:
            assert c.execute(f"select count(*) from (select {L} from '{v}' except all select {L} from '{f}')").fetchone()[0] == 0
            assert c.execute(f"select count(*) from '{v}'").fetchone()[0] == want.num_rows
        else:
            a_, b_ = pl.read_parquet(v), pl.from_arrow(want); assert a_.equals(b_), (k, cols)
        # DataFusion (arrow-rs) uses the page index: a filter reads single pages through the offset index
        x = want.column_names[0]; ctx = df.SessionContext(df.SessionConfig({"datafusion.execution.parquet.pushdown_filters": "true", "datafusion.execution.parquet.enable_page_index": "true", "datafusion.execution.parquet.reorder_filters": "true"}))
        if pa.types.is_primitive(want.schema.field(0).type) and want.num_rows:
            lit = want.column(0)[want.num_rows // 2].as_py()
            if lit is not None:
                mask = pa.compute.sum(pa.compute.equal(want.column(0), pa.scalar(lit, want.schema.field(0).type))).as_py()
                ctx.register_parquet("t", v); e = df.col(f'"{x}"') == df.lit(pa.scalar(lit, want.schema.field(0).type))
                got = ctx.table("t").filter(e).to_arrow_table(); assert got.num_rows == mask, (k, x, got.num_rows, mask); checked += 1
        assert z.get(ep, "b/" + k) == open(f, "rb").read()
z.stop(p); s = z.stats(arm, store); v = z.run(arm, "verify", "-store", store, "-deep")
src = sum(os.path.getsize(f) for f in files)
print(json.dumps(dict(arm=arm, files=len(files), projections=n, page_index_queries=checked, view_mb=round(view / 1e6, 1), new_bytes=view - reused, unique=s["scope_unique_chunk_bytes"], src=src, make_ms=round(1000 * made / n, 1), verify=v.returncode)))
subprocess.run(["rm", "-rf", store, tmp])
