"""Held-out C: a GeoParquet file of another writer: views of columns with and without the geometry."""
import sys, os, json, subprocess, time, z, pyarrow.parquet as pq
f = z.WORK + "/data/ho/c/nz.parquet"; port = 9950; store = z.WORK + "/stores/geo"; subprocess.run(["rm", "-rf", store]); os.makedirs(store); ep = f"http://127.0.0.1:{port}"
F = pq.ParquetFile(f); names = F.schema_arrow.names; geo = json.loads(F.schema_arrow.metadata.get(b"geo") or F.metadata.metadata[b"geo"]); g = geo["primary_column"]; other = [n for n in names if n != g]
print(F.metadata.created_by, F.metadata.num_rows, F.metadata.num_row_groups, names, g)
p = z.serve("cand", store, port); z.ok(z.signed("PUT", ep + "/lab")); z.put(ep, "lab/s", open(f, "rb").read())
for cols, rg in [([other[0]], None), (other[:2] + [g], "0"), (other, None)]:
    t = time.time(); r = z.run("cand", "dataset", "columns", "-endpoint", ep, "-columns", ",".join(cols), *(["-row-groups", rg] if rg else []), "s3://lab/s", "s3://lab/v"); assert not r.returncode, r.stderr; w = time.time() - t; r = json.loads(r.stdout)
    v = z.WORK + "/tmp-geo.parquet"; open(v, "wb").write(z.get(ep, "lab/v")); V = pq.ParquetFile(v)
    want = (F.read_row_groups([0], columns=cols) if rg else F.read(columns=cols)); got = V.read(); assert got.equals(want), cols
    md = V.metadata.metadata or {}; has = b"geo" in md; assert has == (g in cols)
    if has: import geopandas; d = geopandas.read_parquet(v); assert len(d) == want.num_rows and set(json.loads(md[b"geo"])["columns"]) == {g}; print("geopandas", len(d), d.crs.to_epsg() if d.crs else None)
    print(cols, rg, "view", r["bytes"], "new", r["bytes"] - r["reused_bytes"], "s", round(w, 2)); os.remove(v)
z.stop(p); print("verify", z.run("cand", "verify", "-store", store, "-deep").returncode); subprocess.run(["rm", "-rf", store])
