#!/usr/bin/env python3
"""held.py DIR fetch | held.py DIR queries OUT.json: the held-out tables and their queries (HOLDOUT.md)."""
import json, os, re, sys, urllib.request
from concurrent.futures import ThreadPoolExecutor

SPEC = {  # table: (lookup column, columns read, window column, number)
    "btc": ("hash", ["hash", "block_number", "output_value"], "block_timestamp", "output_value"),
    "fhv": ("Affiliated_base_number", ["dispatching_base_num", "pickup_datetime", "PUlocationID"], "pickup_datetime", "PUlocationID"),
    "wiki": ("title", ["id", "title", "text"], "id", "length"),
}


def fetch(d):
    host = "https://aws-public-blockchain.s3.us-east-2.amazonaws.com/"
    jobs = [("fhv/fhv_tripdata_2022-%02d.parquet" % m, "https://d37ci6vzurychx.cloudfront.net/trip-data/fhv_tripdata_2022-%02d.parquet" % m) for m in range(1, 7)]
    jobs.append(("wiki/train-00000-of-00001.parquet", "https://huggingface.co/datasets/wikimedia/wikipedia/resolve/main/20231101.simple/train-00000-of-00001.parquet"))
    for m in ("2011-03", "2011-04"):
        x = urllib.request.urlopen(host + "?list-type=2&prefix=v1.0/btc/transactions/date=" + m).read().decode()
        jobs += [("btc/" + k.split("transactions/")[1], host + k) for k in re.findall(r"<Key>(.*?)</Key>", x)]

    def one(j):
        p = d + "/" + j[0]
        os.makedirs(os.path.dirname(p), exist_ok=True)
        urllib.request.urlretrieve(j[1], p)
        return os.path.getsize(p)
    with ThreadPoolExecutor(8) as e:
        print(len(jobs), "files", sum(e.map(one, jobs)) / 1e6, "MB")


def queries(d, out):
    import duckdb
    q = {}
    for t, (look, cols, win, num) in SPEC.items():
        con = duckdb.connect()
        con.sql("SET threads=4; SET TimeZone='UTC'")
        con.sql("CREATE VIEW t AS SELECT * FROM read_parquet('%s/%s/**/*.parquet', hive_partitioning=true, union_by_name=true)" % (d, t))
        one = lambda s: con.sql(s).fetchall()
        lit = lambda v: "'%s'" % str(v).replace("'", "''")
        vals = [r[0] for r in one("SELECT \"%s\" v FROM (SELECT DISTINCT \"%s\" FROM t WHERE \"%s\" IS NOT NULL) ORDER BY hash(v || '213') LIMIT 3" % (look, look, look))]
        c = {"lookup %d" % (i + 1): [cols, '"%s" = %s' % (look, lit(v))] for i, v in enumerate(vals)}
        c["lookup of nothing"] = [cols, '"%s" = %s' % (look, lit(vals[0][:-1] + "~"))]
        if win == "id":
            a, b = one("SELECT quantile_disc(%s, 0.5), quantile_disc(%s, 0.52) FROM t" % (win, win))[0]
        else:
            a, b = one("SELECT min(%s), max(%s) FROM t" % (win, win))[0]
            a, b = a + (b - a) * 0.5, a + (b - a) * 0.52
            a, b = str(a)[:19], str(b)[:19]
        c["window"] = [cols, "%s >= %s AND %s < %s" % (win, lit(a), win, lit(b))]
        if num != "length":
            hi, mid = one('SELECT quantile_disc("%s", 0.9999), quantile_disc("%s", 0.5) FROM t' % (num, num))[0]
            c["extremes"] = [cols, '"%s" > %r' % (num, hi)]
            c["control"] = [cols, '"%s" >= %r' % (num, mid)]
        q[t] = c
    json.dump(q, open(out, "w"), indent=1)


fetch(sys.argv[1]) if sys.argv[2] == "fetch" else queries(sys.argv[1], sys.argv[3])
