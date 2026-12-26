#!/usr/bin/env python3
"""Selections against independent readers. lab.py check WORK BIN DATA QUERIES [SEED]: random conditions over every table below DATA
(a directory of Parquet files each); DuckDB, which shares no code with ZeroS3, answers from the local files and from the view."""
import atexit, datetime, decimal, glob, json, os, random, subprocess, sys, threading, time, uuid
import boto3, botocore.config, duckdb, pyarrow as pa, pyarrow.parquet as pq

KEY, SECRET, REGION = "testkey", "testsecret0123456789", "us-east-1"
ENV = dict(os.environ, AWS_ACCESS_KEY_ID=KEY, AWS_SECRET_ACCESS_KEY=SECRET, AWS_REGION=REGION)


class Server:
    def __init__(self, z, store, port, *flags):
        self.z, self.port, self.url = z, port, "http://127.0.0.1:%d" % port
        self.p = subprocess.Popen([z, "serve", "-store", store, "-addr", "127.0.0.1:%d" % port, *flags], env=ENV, stdout=open(store + ".log", "ab"), stderr=subprocess.STDOUT)
        atexit.register(self.p.kill)
        self.s3 = boto3.client("s3", endpoint_url=self.url, aws_access_key_id=KEY, aws_secret_access_key=SECRET, region_name=REGION,
                               config=botocore.config.Config(s3={"addressing_style": "path"}, max_pool_connections=32, retries={"max_attempts": 1}))
        for _ in range(500):
            try:
                self.s3.list_buckets()
                return
            except Exception:
                time.sleep(0.02)
        raise SystemExit("no server")

    def stop(self):
        self.p.terminate()
        self.p.wait()

    def cli(self, *a, ok=True):
        r = subprocess.run([self.z, *a[:2], "-endpoint", self.url, *a[2:]], env=ENV, capture_output=True, text=True)
        if ok and r.returncode:
            raise RuntimeError(r.stderr)
        return r

    def open(self, root, where="", columns=(), trust=False, name="t"):
        a = ["view", "open"] + (["-where", where] if where else []) + (["-columns", ",".join(columns)] if columns else []) + (["-trust-statistics"] if trust else [])
        return json.loads(self.cli(*a, "%s=%s" % (name, root)).stdout)

    def end(self, v):
        self.cli("view", "end", v["view"])

    def cpu(self):
        f = open("/proc/%d/stat" % self.p.pid).read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")

    def peak(self):
        return int([l for l in open("/proc/%d/status" % self.p.pid) if l.startswith("VmHWM")][0].split()[1]) / 1e3


def duck(srv=None):
    c = duckdb.connect()
    c.sql("SET threads=2; SET TimeZone='UTC'")
    if srv:
        c.sql("LOAD httpfs")
        c.sql("CREATE SECRET (TYPE s3, KEY_ID '%s', SECRET '%s', REGION '%s', ENDPOINT '127.0.0.1:%d', URL_STYLE 'path', USE_SSL false)" % (KEY, SECRET, REGION, srv.port))
    return c


def put(srv, bucket, prefix, d):
    try:
        srv.s3.create_bucket(Bucket=bucket)
    except Exception:
        pass
    for f in sorted(glob.glob(d + "/**/*", recursive=True)):
        if os.path.isfile(f):
            srv.s3.upload_file(f, bucket, prefix + "/" + os.path.relpath(f, d))


def ident(c):
    return '"%s"' % c.replace('"', '""')


def lit(v):
    if v is None:
        return None
    if isinstance(v, bool):
        return "true" if v else "false"
    if isinstance(v, (int, decimal.Decimal)):
        return str(v)
    if isinstance(v, float):
        return None if v != v or v in (float("inf"), float("-inf")) else repr(v)
    if isinstance(v, (datetime.datetime, datetime.date)):
        return "'%s'" % (v.isoformat(sep=" ") if isinstance(v, datetime.datetime) else v.isoformat())
    if isinstance(v, str):
        return "'%s'" % v.replace("'", "''")
    return None


def leaves(files):
    """name -> values seen in some row groups of some files, for flat columns of types with an order"""
    out = {}
    for f in files:
        p = pq.ParquetFile(f)
        for fld in p.schema_arrow:
            if pa.types.is_nested(fld.type) or pa.types.is_time(fld.type) or pa.types.is_duration(fld.type) or pa.types.is_binary(fld.type) or pa.types.is_large_binary(fld.type):
                continue
            g = random.randrange(p.num_row_groups) if p.num_row_groups else None
            if g is None:
                continue
            col = p.read_row_group(g, columns=[fld.name]).column(0) if False else p.read_row_group(g, columns=[fld.name]).column(fld.name)
            try:
                v = [col[random.randrange(len(col))].as_py() for _ in range(6)] if len(col) else []
            except ValueError:  # nanoseconds that datetime cannot hold
                continue
            out.setdefault(fld.name, []).extend(v)
    return {c: [lit(x) for x in v if lit(x) is not None] for c, v in out.items()}


def condition(cols, r, depth=0):
    names = sorted(cols)
    if depth < 2 and r.random() < 0.45:
        op = r.choice([" AND ", " AND ", " OR "])
        return op.join("(%s)" % condition(cols, r, depth + 1) for _ in range(r.choice([2, 2, 3])))
    c = r.choice(names)
    v = cols[c]
    k = r.random()
    if k < 0.08 or not v:
        return "%s IS %sNULL" % (ident(c), r.choice(["", "NOT "]))
    a, b = r.choice(v), r.choice(v)
    if k < 0.45:
        return "%s = %s" % (ident(c), a)
    if k < 0.55:
        return "%s %sIN (%s)" % (ident(c), r.choice(["", "", "NOT "]), ", ".join(r.sample(v, min(len(v), 3))))
    if k < 0.65:
        return "%s %sBETWEEN %s AND %s" % (ident(c), r.choice(["", "", "NOT "]), a, b)
    return "%s %s %s" % (ident(c), r.choice(["<", "<=", ">", ">=", "!=", "<>"]), a)


def check(work, z, data, queries, seed):
    random.seed(seed)
    os.makedirs(work)
    srv = Server(z, work + "/store", 9310)
    bad, total = 0, dict(queries=0, groups=0, kept=0, unjudged=0, matching=0, refused=0)
    for d in sorted(os.listdir(data)):
        files = sorted(glob.glob("%s/%s/**/*.parquet" % (data, d), recursive=True))
        put(srv, "lake", d, data + "/" + d)
        cols = leaves(files)
        qs = [condition(cols, random) for _ in range(queries)]
        rows, lock, at = [], threading.Lock(), iter(range(queries))

        def work1():
            con = duck(srv)
            while True:
                with lock:
                    i = next(at, None)
                if i is None:
                    return
                w = qs[i]
                hive = ", hive_partitioning=true" if "=" in files[0][len(data):] else ""
                pick = random.sample(sorted(cols), min(3, len(cols)))
                q = "SELECT count(*), sum(hash(COLUMNS(*)::VARCHAR)::HUGEINT) FROM (SELECT %s FROM read_parquet(%s, union_by_name=true%s) WHERE " + w.replace("%", "%%") + ")"
                sel = ", ".join(ident(c) for c in pick)
                try:
                    want = con.sql(q % (sel, repr(files), hive)).fetchall()
                except duckdb.Error as e:
                    with lock:
                        total["refused"] += 1  # DuckDB does not take the condition
                    continue
                try:
                    v = srv.open("s3://lake/" + d, w, pick if i % 2 else ())
                    got = con.sql(q % (sel, "'s3://%s/t/**/*.parquet'" % v["bucket"], hive)).fetchall()
                    x = v["members"][0]["selected"]
                    if "=" not in files[0][len(data):]:  # exactly what it says is there
                        n = con.sql("SELECT count(*) FROM read_parquet('s3://%s/t/**/*.parquet', union_by_name=true)" % v["bucket"]).fetchall()[0][0]
                        assert n == x["rows_kept"], (n, x)
                    srv.end(v)
                except Exception as e:
                    v, got = {"members": [{"selected": {}}]}, str(e)[:300]
                s = v["members"][0]["selected"]
                with lock:
                    rows.append((w, want, got, s))
        ts = [threading.Thread(target=work1) for _ in range(2)]
        [t.start() for t in ts]
        [t.join() for t in ts]
        s = [r[3] for r in rows if r[3]]
        wrong = [r for r in rows if r[1] != r[2]]
        bad += len(wrong)
        for w in wrong[:5]:
            print("WRONG", d, w[:3], json.dumps(w[3]))
        g, k = sum(x["row_groups"] for x in s), sum(x["row_groups_kept"] for x in s)
        print("%-22s files %3d queries %3d wrong %d groups %6d kept %6d (matching queries %d) unjudged %d decoded %d wrong stats %d" % (
            d, len(files), len(rows), len(wrong), g, k, sum(1 for r in rows if r[1][0][0]), sum(x["row_groups_unjudged"] for x in s), sum(x["facts_made"] for x in s), sum(x["statistics_wrong"] for x in s)), flush=True)
        total["queries"] += len(rows)
        total["groups"] += g
        total["kept"] += k
    print(json.dumps(dict(total, wrong=bad)))
    srv.stop()
    return bad


if __name__ == "__main__":
    if sys.argv[1] == "check":
        sys.exit(1 if check(sys.argv[2], sys.argv[3], sys.argv[4], int(sys.argv[5]), int(sys.argv[6]) if len(sys.argv) > 6 else 1) else 0)
