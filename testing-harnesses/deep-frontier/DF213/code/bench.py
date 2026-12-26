#!/usr/bin/env python3
"""bench.py WORK NEW PIN DATA QUERIES.json ROUNDS [duckdb|pyarrow|polars]: one JSON row per measurement.
QUERIES: {"table": {"label": [columns, condition]}}. Arms: pin (the reader alone, against the pin's build), again (the same, A/A), native (the reader alone, against the new build),
first (view opened without facts), view (facts are there), trust (footer statistics only)."""
import json, os, shutil, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import *
import pyarrow.compute as pc, pyarrow.dataset as ds, pyarrow.fs as pafs


def io(srv):
    x = dict(l.split(": ") for l in open("/proc/%d/io" % srv.p.pid).read().splitlines())
    return int(x["rchar"]), int(x["wchar"])


def ask(engine, srv, root, hive, cols, where):
    """the rows for which where is true, read by a client that starts anew"""
    sel = ", ".join(ident(c) for c in cols)
    if engine == "duckdb":
        c = duck(srv)
        r = c.sql("SELECT count(*), sum(hash(COLUMNS(*)::VARCHAR)::HUGEINT) FROM (SELECT %s FROM read_parquet('%s/**/*.parquet', union_by_name=true, hive_partitioning=%s) WHERE %s)" % (sel, root, str(hive).lower(), where)).fetchall()
        return r[0]
    if engine == "polars":
        import polars as pl
        o = {"aws_access_key_id": KEY, "aws_secret_access_key": SECRET, "aws_region": REGION, "endpoint_url": srv.url, "aws_allow_http": "true"}
        lf = pl.scan_parquet(root + "/**/*.parquet", storage_options=o, hive_partitioning=hive, missing_columns="insert", extra_columns="ignore")
        return pl.SQLContext(t=lf).execute("SELECT %s FROM t WHERE %s" % (sel, where)).collect().shape
    raise SystemExit(engine)


def main():
    work, new, pin, data, queries, rounds = sys.argv[1:7]
    engine = sys.argv[7] if len(sys.argv) > 7 else "duckdb"
    q = json.load(open(queries))
    os.makedirs(work)
    srvs = {}
    for name, z, port in (("new", new, 9320), ("pin", pin, 9321)):
        srvs[name] = Server(z, work + "/" + name, port)
        for t in q:
            put(srvs[name], "lake", t, data + "/" + t)
    for t in q:
        hive = any("=" in p for p, _, _ in os.walk(data + "/" + t))
        for label, (cols, where) in q[t].items():
            want = None
            for i in range(int(rounds)):
                arms = ["pin", "again", "native", "first", "view", "trust"]
                for arm in arms if i % 2 == 0 else ["again", "pin", "first", "view", "trust", "native"]:
                    srv = srvs["pin" if arm in ("pin", "again") else "new"]
                    if arm == "first":  # a store without facts
                        srv.stop()
                        shutil.rmtree(work + "/new/facts", ignore_errors=True)
                        srvs["new"] = srv = Server(new, work + "/new", 9320)
                    a, c0, t0 = io(srv), srv.cpu(), time.time()
                    row = dict(table=t, query=label, arm=arm, round=i, engine=engine)
                    if arm in ("pin", "again", "native"):
                        got = ask(engine, srv, "s3://lake/" + t, hive, cols, where)
                    else:
                        v = srv.open("s3://lake/" + t, where, cols, trust=arm == "trust")
                        row["open_s"] = round(time.time() - t0, 4)
                        got = ask(engine, srv, "s3://%s/t" % v["bucket"], hive, cols, where)
                        s = v["members"][0]["selected"]
                        row.update({k: s[k] for k in ("files", "files_kept", "row_groups", "row_groups_kept", "bytes", "facts", "facts_made", "decoded_bytes")})
                    row["wall_s"] = round(time.time() - t0, 4)
                    b = io(srv)
                    row.update(cpu_s=round(srv.cpu() - c0, 3), read_mb=round((b[0] - a[0]) / 1e6, 2), sent_mb=round((b[1] - a[1]) / 1e6, 2), rows=got[0])
                    if arm not in ("pin", "again", "native"):
                        srv.end(v)
                    want = want or got
                    assert got == want, (t, label, arm, got, want)
                    print(json.dumps(row), flush=True)
    f = work + "/new/facts"
    print(json.dumps(dict(facts_bytes=sum(os.path.getsize(os.path.join(f, x)) for x in os.listdir(f)), peak_mb={k: round(s.peak()) for k, s in srvs.items()})))


if __name__ == "__main__":
    main()
