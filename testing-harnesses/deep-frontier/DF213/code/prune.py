#!/usr/bin/env python3
"""prune.py REPO DIR QUERIES.json: how many row groups each evidence keeps, against those that DuckDB finds a matching row in.
QUERIES: {"label": ["condition", ...]}"""
import collections, glob, json, os, subprocess, sys, tempfile
import duckdb, pyarrow.parquet as pq

repo, d, queries = sys.argv[1], os.path.abspath(sys.argv[2]), json.load(open(sys.argv[3]))
files = sorted(glob.glob(d + "/**/*.parquet", recursive=True))
start = {}
for i, f in enumerate(files):
    m, at = pq.ParquetFile(f).metadata, 0
    for g in range(m.num_row_groups):
        start[f, g] = at
        at += m.row_group(g).num_rows
ends = collections.defaultdict(list)
for (f, g), at in start.items():
    ends[f].append(at)
con = duckdb.connect()
con.sql("SET TimeZone='UTC'")
where = [w for l in queries.values() for w in l]
q = tempfile.NamedTemporaryFile("w", suffix=".json", delete=False)
json.dump(dict(Root=d, Files=files, Where=where), q)
q.close()
out = subprocess.run(["go", "test", "-v", "-tags", "df213lab", "-run", "TestDF213Prune", "."], cwd=repo, env=dict(os.environ, DF213_IN=q.name), capture_output=True, text=True).stdout
rows = {}
for l in out.splitlines():
    if l.startswith("{"):
        r = json.loads(l)
        if "where" in r:
            rows[r["where"]] = r
        else:
            print(json.dumps(r))
assert len(rows) == len(set(where)), out[-2000:]
import bisect
for label, l in queries.items():
    t = collections.Counter()
    for w in l:
        true = set()
        for f, n in con.sql("SELECT filename, file_row_number FROM read_parquet(%r, union_by_name=true, filename=true, file_row_number=true, hive_partitioning=true) WHERE %s" % (files, w)).fetchall():
            true.add((files.index(f), bisect.bisect_right(ends[f], n) - 1))
        r = rows[w]
        t["all"] += r["groups"]
        t["true"] += len(true)
        for k, v in r["kept"].items():
            t["kept " + k] += len(v)
        for k, v in r["kept"].items():
            assert k == "footer" or true <= {tuple(x) for x in v}, (w, k)
        for k in ("minmax", "intervals", "filter+minmax", "all"):
            assert not true or k in r["kept"], (w, k)
    print(json.dumps(dict(queries=label, n=len(l), **t)))
