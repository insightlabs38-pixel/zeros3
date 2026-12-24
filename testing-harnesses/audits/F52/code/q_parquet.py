"""Run fixed Parquet queries with independent readers (pyarrow C++ S3, DuckDB over fsspec/s3fs, pyarrow local)
and print one JSON line per query: wall, client CPU, result digest. The proxy log gives requests and bytes."""
import os, sys, json, time, hashlib, resource, argparse
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.dataset as ds, pyarrow.fs as pafs, pyarrow.compute as pc
AK, SK = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"

QUERIES = {
  # name: (columns, kind)
  "meta":  ([], "count"),                       # footer only
  "flag":  (["store_and_fwd_flag"], "agg"),     # a tiny column (kB per row group)
  "fare":  (["fare_amount"], "agg"),            # one ~1 MB column per row group
  "three": (["tpep_pickup_datetime", "trip_distance", "total_amount"], "agg"),
  "full":  (None, "agg"),                       # dense scan
}

def digest(tbl):
    h = hashlib.sha256()
    for c in tbl.column_names:
        col = tbl[c].combine_chunks() if tbl.num_rows else tbl[c]
        h.update(c.encode()); h.update(str(pc.sum(pc.hash_64(col) if False else pc.count(col)).as_py()).encode())
        if pa.types.is_floating(col.type) or pa.types.is_integer(col.type):
            h.update(str(pc.sum(col).as_py()).encode())
    return h.hexdigest()[:16]

def pa_fs(port):
    return pafs.S3FileSystem(access_key=AK, secret_key=SK, endpoint_override=f"127.0.0.1:{port}", scheme="http", region="us-east-1")

def run_pyarrow(fs, paths, q, pre_buffer):
    cols, kind = QUERIES[q]
    dset = ds.dataset(paths, format=ds.ParquetFileFormat(default_fragment_scan_options=ds.ParquetFragmentScanOptions(pre_buffer=pre_buffer)), filesystem=fs)
    if kind == "count":
        return {"rows": dset.count_rows()}
    t = dset.to_table(columns=cols, use_threads=True)
    return {"rows": t.num_rows, "digest": digest(t)}

def run_duckdb(paths, q, port):
    import duckdb, s3fs
    f = s3fs.S3FileSystem(key=AK, secret=SK, client_kwargs={"endpoint_url": f"http://127.0.0.1:{port}", "region_name": "us-east-1"},
                          config_kwargs={"s3": {"addressing_style": "path"}}, use_listings_cache=False, default_block_size=int(os.environ.get("BLOCK", 5*2**20)))
    con = duckdb.connect(); con.register_filesystem(f)
    cols, kind = QUERIES[q]
    src = "read_parquet([" + ",".join("'s3://%s'" % p for p in paths) + "])"
    if kind == "count":
        return {"rows": con.sql(f"select count(*) from {src}").fetchall()[0][0]}
    sel = "*" if cols is None else ",".join(cols)
    t = con.sql(f"select {sel} from {src}").arrow()
    if hasattr(t, "read_all"): t = t.read_all()
    return {"rows": t.num_rows, "digest": digest(t)}

if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--reader", default="pyarrow")   # pyarrow | pyarrow-nobuf | duckdb | local
    ap.add_argument("--port", type=int, default=9100)
    ap.add_argument("--q", default="fare")
    ap.add_argument("paths", nargs="+")
    a = ap.parse_args()
    r0 = resource.getrusage(resource.RUSAGE_SELF); t0 = time.perf_counter()
    if a.reader == "local":
        out = run_pyarrow(pafs.LocalFileSystem(), a.paths, a.q, True)
    elif a.reader.startswith("pyarrow"):
        out = run_pyarrow(pa_fs(a.port), a.paths, a.q, a.reader == "pyarrow")
    else:
        out = run_duckdb(a.paths, a.q, a.port)
    wall = time.perf_counter() - t0; r1 = resource.getrusage(resource.RUSAGE_SELF)
    out.update(reader=a.reader, q=a.q, wall_s=round(wall, 4), cpu_s=round((r1.ru_utime + r1.ru_stime) - (r0.ru_utime + r0.ru_stime), 4))
    print(json.dumps(out))
