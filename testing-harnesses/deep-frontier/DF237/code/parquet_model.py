#!/usr/bin/env python3
# The strongest table layout for the same records: Parquet sorted by (contig, begin), with begin, end and the line, row groups of
# ROWS rows (zstd). For each region: the row groups that statistics keep (contig = c, min begin < e, max end > b), the bytes of
# their line column, and DuckDB's own answer (local file) with its time.
# Usage: parquet_model.py PRESET FILE REGIONS_FILE OUT.parquet ROWS
import duckdb, hashlib, json, sys, time
import pyarrow as pa, pyarrow.parquet as pq

preset, src, regions, out, rows = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4], int(sys.argv[5])
C, B, E, L = [], [], [], []
for raw in open(src, "rb"):
    line = raw.rstrip(b"\r\n")
    if not line or line.startswith(b"#") or preset == "bed" and (line.startswith(b"track") or line.startswith(b"browser")):
        continue
    f = line.split(b"\t")
    if preset == "bed":
        b, e = int(f[1]), int(f[2])
    elif preset == "gff":
        b, e = int(f[3]) - 1, int(f[4])
    else:
        b = int(f[1]) - 1
        e = b + len(f[3])
        for kv in f[7].split(b";"):
            if kv.startswith(b"END="):
                try:
                    if int(kv[4:]) > b:
                        e = int(kv[4:])
                except ValueError:
                    pass
                break
    C.append(f[0].decode()); B.append(b); E.append(e); L.append(line.decode())
t = pa.table({"contig": C, "begin": B, "end": E, "line": L})
pq.write_table(t, out, row_group_size=rows, compression="zstd")
md = pq.ParquetFile(out).metadata
groups = []
for i in range(md.num_row_groups):
    g = md.row_group(i)
    st = {g.column(j).path_in_schema: g.column(j).statistics for j in range(g.num_columns)}
    groups.append((st["contig"].min, st["contig"].max, st["begin"].min, st["end"].max, sum(g.column(j).total_compressed_size for j in range(g.num_columns))))
con = duckdb.connect()
import os
print(json.dumps({"file_bytes": os.path.getsize(out), "row_groups": md.num_row_groups, "rows": md.num_rows}))
for r in open(regions).read().split("\n"):
    if not r:
        continue
    c, _, span = r.rpartition(":")
    if not c:
        c, b, e = r, 0, 1 << 62
    else:
        x, _, y = span.partition("-")
        b, e = int(x) - 1, int(y)
    keep = [g for g in groups if g[0] <= c <= g[1] and g[2] < e and g[3] > b]
    t0 = time.perf_counter()
    res = con.execute("select line from read_parquet(?) where contig = ? and begin < ? and \"end\" > ?", [out, c, e, b]).fetchall()
    dt = time.perf_counter() - t0
    h = hashlib.sha256()
    for (l,) in res:
        h.update(l.encode() + b"\n")
    print(json.dumps({"region": r, "groups": len(keep), "group_bytes": sum(g[4] for g in keep), "lines": len(res), "sha256": h.hexdigest(), "seconds": dt}))
