"""lab.py ZEROS3 WORK SET [ROUNDS] [JARS...]: the versions of a real dataset, published, consumed and read, against the ways without this section. One JSON line per result."""
import sys, random, xml.etree.ElementTree as ET
from lib import *
os.environ["PYICEBERG_DOWNCAST_NS_TIMESTAMP_TO_US_ON_WRITE"] = "true"
from pyiceberg.catalog.sql import SqlCatalog
from pyiceberg.table import StaticTable
Z, W, SET = sys.argv[1:4]; ROUNDS = int(sys.argv[4]) if len(sys.argv) > 4 else 3; JARS = sys.argv[5:]
CACHE = os.environ.get("CACHE", "cache")
def get(url):
    p = CACHE + "/" + hashlib.sha256(url.encode()).hexdigest()
    if not os.path.exists(p):
        os.makedirs(CACHE, exist_ok=True); subprocess.run(["curl", "-sSf", "--retry", "4", "-o", p + ".part", url], check=True); assert os.path.getsize(p + ".part") > 0; os.rename(p + ".part", p)
    return p
def ghcn(years):
    """NOAA's daily climate data as they publish them: YEAR=/ELEMENT=/ and Snappy files. The bucket's list says which there are."""
    out = {}
    for y in years:
        b = "https://noaa-ghcn-pds.s3.amazonaws.com/"; r = open(get(b + f"?list-type=2&prefix=parquet/by_year/YEAR={y}/"), "rb").read()
        for k in ET.fromstring(r).iter("{http://s3.amazonaws.com/doc/2006-03-01/}Key"):
            if k.text.endswith(".parquet"): out[k.text[len("parquet/by_year/"):]] = get(b + k.text)
    return out
def btc(table, a, b):
    """The Bitcoin tables that AWS publishes: date=YYYY-MM-DD/, one file a day, written by Spark, with nested columns in transactions."""
    import datetime as dt
    out = {}; d = dt.date.fromisoformat(a); u = "https://aws-public-blockchain.s3.us-east-2.amazonaws.com/"; todo = []
    while d < dt.date.fromisoformat(b): todo.append(str(d)); d += dt.timedelta(1)
    def day(d):
        r = open(get(u + f"?list-type=2&prefix=v1.0/btc/{table}/date={d}/"), "rb").read()
        return {k.text.split(f"/{table}/")[1]: get(u + k.text) for k in ET.fromstring(r).iter("{http://s3.amazonaws.com/doc/2006-03-01/}Key") if k.text.endswith(".parquet")}
    from concurrent.futures import ThreadPoolExecutor
    with ThreadPoolExecutor(8) as ex:
        for x in ex.map(day, todo): out |= x
    return out
def taxi(year): return {f"year={year}/month={m:02}/green.parquet": get(f"https://d37ci6vzurychx.cloudfront.net/trip-data/green_tripdata_{year}-{m:02}.parquet") for m in range(1, 13)}
def versions(name):
    """Directories, one per version, made of links; what happens is in HOLDOUT.md."""
    kind, a, b = name.split(":"); out = []; cur = {}
    def snap(): out.append(dict(cur))
    files = taxi(a) if kind == "taxi" else ghcn(range(int(a), int(b))) if kind == "ghcn" else btc(kind, a, b)
    keys = sorted(files); groups = sorted({k.split("/")[1 if kind == "taxi" else 0] for k in keys}); groups = [groups[i:i + max(1, len(groups) // 12)] for i in range(0, len(groups), max(1, len(groups) // 12))]
    first = len(groups) // 2
    for i, g in enumerate(groups):
        for k in keys:
            if set(g) & set(k.split("/")): cur[k] = files[k]
        if i >= first - 1: snap()
    r = random.Random(name)
    def rewrite(k, more):
        p = f"{W}/made-{len(out)}-{hashlib.sha256(k.encode()).hexdigest()[:8]}.parquet"
        f = pq.ParquetFile(cur[k]); t = f.read().take(pa.array(range(f.metadata.num_rows - 1, -1, -1)))  # the same types, INT96 too
        if more: t = t.append_column("note", pa.array(["checked"] * t.num_rows))
        pq.write_table(t, p, compression="zstd", use_deprecated_int96_timestamps=any(f.metadata.schema.column(i).physical_type == "INT96" for i in range(f.metadata.num_columns))); cur[k] = p
    hit = r.sample(sorted(cur), max(1, len(cur) // 12))
    for k in hit: rewrite(k, False)  # in place: the same rows in another order
    snap()
    for k in hit[:1] + r.sample(sorted(cur), 1): rewrite(k, True)  # in place: a column more
    snap()
    for k in [k for k in cur if set(groups[0]) & set(k.split("/"))]: del cur[k]  # a period goes
    snap(); snap()  # nothing changes
    return out
def lay(v, d):
    for k, p in v.items():
        os.makedirs(os.path.dirname(f"{d}/{k}"), exist_ok=True); os.link(p, f"{d}/{k}")
def size(d): return sum(os.lstat(os.path.join(r, f)).st_blocks * 512 for r, _, fs in os.walk(d) for f in fs)
def say(**k): print(json.dumps({"set": SET, **k}), flush=True)
def timed(s, fn):
    c, b, t = s.cpu(), s.written(), time.perf_counter(); r = fn(); return r, {"s": round(time.perf_counter() - t, 4), "server_cpu_s": round(s.cpu() - c, 3), "server_written": s.written() - b}

shutil.rmtree(W, ignore_errors=True); os.makedirs(W); V = versions(SET); DIRS = []
for i, v in enumerate(V): d = f"{W}/v{i + 1}"; lay(v, d); DIRS.append(d)
COLS = sorted({c for p in {p for v in V for p in v.values()} for c in pq.read_schema(p).names} | {s.split("=")[0] for k in V[0] for s in k.split("/")[:-1]})
WANT, LISTS, LIKE, BARE = [], [], [], []  # LISTS: null lists taken for empty ones, as pyiceberg reads them; BARE: without the columns that only directories have
INNER = sorted({c for v in V for p in set(v.values()) for c in pq.read_schema(p).names})
def fingerprint(c, src, have, lists=False, like={}, cols=None):
    """An exact multiset digest by one engine over any source: rows and the sum of 128 bits of each row's hash, all columns, missing ones null, numbers as text, times as microseconds of UTC."""
    # like: nested columns are cast to the types there, by the names of their fields, whose order differs from reader to reader.
    ex = "||'|'||".join(f"coalesce({'epoch_us' if have[x].startswith('TIMESTAMP') else ''}(\"{x}\"{'::' + like[x] if 'STRUCT' in like.get(x, '') else ''})::varchar,'{'[]' if lists and have[x].endswith('[]') else '~'}')" if x in have else "'~'" for x in (cols or COLS))
    return c.execute(f"select count(*), sum(('0x'||substr(md5(r),1,15))::hugeint)::varchar, sum(('0x'||substr(md5(r),16,15))::hugeint)::varchar from (select {ex} r from {src})").fetchone()
def types(c, src): return {x[0]: x[1] for x in c.execute(f"describe select * from {src}").fetchall()}
loc = duckdb.connect()
for d in DIRS:
    src = f"read_parquet('{d}/**/*.parquet', hive_partitioning=true, hive_types_autocast=false, union_by_name=true)"
    WANT.append(fingerprint(loc, src, types(loc, src))); LISTS.append(fingerprint(loc, src, types(loc, src), True)); LIKE.append(types(loc, src)); BARE.append(fingerprint(loc, src, LIKE[-1], cols=INNER))
say(what="data", versions=[{"files": len(v), "bytes": sum(os.path.getsize(p) for p in v.values()), "rows": w[0]} for v, w in zip(V, WANT)])

def check(url, f):
    c = duck(url); ok = [0, 0, 0]
    for i, w in enumerate(WANT):
        try: src = f(i); t = types(c, src); ok[0] += fingerprint(c, src, t, like=LIKE[i]) == w; ok[1] += fingerprint(c, src, t, True, LIKE[i]) == LISTS[i]; ok[2] += fingerprint(c, src, t, like=LIKE[i], cols=INNER) == BARE[i]
        except Exception as e: print(repr(e)[:300], file=sys.stderr)
    return ok
def wire(cl):
    n = [0, 0]
    def f(http_response, **k): n[0] += 1; n[1] += int(http_response.headers.get("content-length", 0)) if http_response.status_code == 200 else 0
    cl.meta.events.register("after-call", f); return n
for rnd in range(ROUNDS):
    arms = ["zeros3", "add_files", "rewrite"]; random.Random(rnd).shuffle(arms)
    for arm in arms:
        d = f"{W}/r{rnd}-{arm}"; os.makedirs(d); S = Server(Z, d + "/s", int(os.environ.get("PORT", 19320)) + rnd); S.s3.create_bucket(Bucket="lake"); S.s3.create_bucket(Bucket="tables")
        ser = None; tot = {"s": 0, "server_cpu_s": 0, "server_written": 0}; steps = []; sn = []; cap = {"s": 0, "server_cpu_s": 0, "server_written": 0}; known = {}
        if arm != "zeros3":
            cat = SqlCatalog("c", uri=f"sqlite:///{d}/cat.db", warehouse="s3://tables/wh", **props(S.url)); cat.create_namespace("n"); tab = None
        def add(x, y):
            for k in x: x[k] += y[k]
        try:
            for i, dd in enumerate(DIRS):
                S.sync_dir(dd, "lake", "x/")
                if arm == "zeros3":
                    def take():
                        global ser
                        if ser is None: ser = S.json("capture", "create", "-name", "x", "data=s3://lake/x")["series"]
                        else: S.cmd("capture", "take", ser)
                    ser_, t = timed(S, take); add(cap, t); steps.append(t["s"])
                    r, t = timed(S, lambda: S.json("dataset", "publish", ser, "s3://tables/x")); sn.append(r["snapshot_id"]); loc_ = r["metadata"]
                else:
                    def job():
                        """What a job does that brings a directory into a table: it lists, compares with what it saw, and gives the table what is new."""
                        global tab, known
                        now = {o["Key"]: o["ETag"] for pg in S.s3.get_paginator("list_objects_v2").paginate(Bucket="lake", Prefix="x/") for o in pg.get("Contents", [])}
                        new = [k for k in now if known.get(k) != now[k]]; gone = [k for k in known if now.get(k) != known[k]]; known = now
                        from pyarrow.fs import S3FileSystem
                        fsx = S3FileSystem(access_key=AK, secret_key=SK, endpoint_override=S.url, region="us-east-1", force_virtual_addressing=False)
                        def read(k):
                            t = pq.read_table("lake/" + k, filesystem=fsx, partitioning=None)
                            if arm == "rewrite":
                                for s in [s for s in k.split("/")[1:-1] if s.split("=")[0] not in t.column_names]: t = t.append_column(s.split("=")[0], pa.array([s.split("=")[1]] * t.num_rows, pa.string()))
                                t = t.append_column("source_file", pa.array([k] * t.num_rows, pa.string()))
                            return t
                        if tab is None: tab = cat.create_table("n.t", schema=read(new[0]).schema)
                        for sch in {str(x): x for x in (pq.read_schema("lake/" + k, filesystem=fsx) for k in new)}.values():
                            if set(sch.names) - {f.name for f in tab.schema().fields}:
                                with tab.update_schema() as u: u.union_by_name(sch)
                        if arm == "add_files":
                            if fresh := [f"s3://lake/{k}" for k in new if k not in gone]: tab.add_files(fresh)  # a path in place, or one that went, it has no way to say
                        else:
                            from pyiceberg.expressions import In
                            with tab.transaction() as tx:
                                if gone: tx.delete(In("source_file", gone))
                                if new: tx.append(pa.concat_tables([read(k) for k in new], promote_options="permissive"))
                    r, t = timed(S, job); sn.append(str(tab.current_snapshot().snapshot_id)); loc_ = tab.metadata_location
                add(tot, t); steps.append(t["s"]) if arm != "zeros3" else steps.append(round(steps.pop() + t["s"], 4))
        except Exception as e:
            if arm == "zeros3": raise
            say(what="table", arm=arm, round=rnd, failed_at=i + 1, of=len(V), why=str(e).strip().splitlines()[0][:200]); S.stop(); continue
        if arm == "zeros3": add(tot, cap)
        S.stop(); grown = size(d + "/s"); S.start()
        n = check(S.url, lambda i: f"iceberg_scan('{loc_}', snapshot_from_id={sn[i]})")
        say(what="table", arm=arm, round=rnd, **{k: round(v, 3) for k, v in tot.items()}, steps=steps, store=grown, right=n[0], but_for_null_lists=n[1], but_for_directories=n[2], of=len(V))
        if arm != "zeros3": S.stop(); continue
        # A consumer that has version i and wants i + 1: the whole of it, a walk that lists and compares, or the feed.
        for way in random.Random(rnd).sample(["feed", "walk", "whole"], 3):
            t0 = [0, 0, 0]
            for i in range(1, len(V)):
                out = f"{d}/{way}{i}"; have = V[i - 1]
                if way == "walk":  # against a copy of the version in a bucket, as nothing else says what a version was
                    S.sync_dir(DIRS[i], "lake", "walk/"); os.makedirs(out)
                    etag = {k: hashlib.md5(open(p, "rb").read()).hexdigest() for k, p in have.items()}
                    import boto3; cl = boto3.client("s3", endpoint_url=S.url, aws_access_key_id=AK, aws_secret_access_key=SK, region_name="us-east-1", config=Config(s3={"addressing_style": "path"}))
                    n = wire(cl); t = time.perf_counter(); k_ = 0
                    for pg in cl.get_paginator("list_objects_v2").paginate(Bucket="lake", Prefix="walk/"):
                        for o in pg.get("Contents", []):
                            k = o["Key"][5:]
                            if etag.get(k) != o["ETag"].strip('"'):
                                b = cl.get_object(Bucket="lake", Key=o["Key"])["Body"].read(); k_ += len(b); os.makedirs(os.path.dirname(f"{out}/{k}"), exist_ok=True); open(f"{out}/{k}", "wb").write(b)
                    t0[0] += time.perf_counter() - t; t0[1] += k_
                    got = {k: f"{out}/{k}" for k in V[i] if os.path.exists(f"{out}/{k}")}
                else:
                    t = time.perf_counter(); r = S.json("dataset", "fetch", "-since", "none" if way == "whole" else str(i), "-out", out, f"{ser}@{i + 1}"); t0[0] += time.perf_counter() - t; t0[1] += r["fetched_bytes"]
                    got = {k: f"{out}/files/{k}" for k in V[i] if os.path.exists(f"{out}/files/{k}")}
                base = have if way != "whole" else {}
                for k, p in V[i].items(): t0[2] += open(got.get(k) or base[k], "rb").read() == open(p, "rb").read()
            say(what="consume", way=way, round=rnd, s=round(t0[0], 3), bytes=t0[1], files_right=t0[2], of=sum(map(len, V[1:])))
        # A derived table kept by the feed alone, outside of the engine: rows and sums per file, by content; compared with a new count of every version.
        c = duckdb.connect(); state = {}; good = 0; t = 0; read = 0
        for i in range(len(V)):
            t1 = time.perf_counter(); f = [json.loads(l) for l in S.cmd("dataset", "changes", "-since", str(i) if i else "none", f"{ser}@{i + 1}").splitlines()]; assert f[-1]["end"]
            for x in f[1:-1]:
                if x["change"] != "added": state.pop((x.get("was") or x)["path"])
            for x in f[1:-1]:
                if x["change"] != "removed":
                    p = f"{W}/v{i + 1}/{x['path']}"; assert hashlib.sha256(open(p, "rb").read()).hexdigest() == x["sha256"]; read += x["size"]
                    state[x["path"]] = c.execute(f"select count(*), count(distinct columns(*)) from '{p}'").fetchone()[0]; assert state[x["path"]] == x["records"]
            t += time.perf_counter() - t1; good += sum(state.values()) == WANT[i][0] and len(state) == len(V[i])
        say(what="derived", round=rnd, s=round(t, 3), read=read, right=good, of=len(V), whole=sum(os.path.getsize(p) for v in V for p in v.values()))
        if rnd == 0:
            ok = [0, 0]; T = StaticTable.from_metadata(loc_, props(S.url)); lc = duckdb.connect(); why = ""
            for i, w in enumerate(WANT):
                try: a = T.scan(snapshot_id=int(sn[i])).to_arrow(); t = types(lc, "a"); ok[0] += fingerprint(lc, "a", t, like=LIKE[i]) == w; ok[1] += fingerprint(lc, "a", t, True, LIKE[i]) == LISTS[i]
                except Exception as e: why = str(e).strip().splitlines()[0][:160]
            say(what="readers", reader="pyiceberg", right=ok[0], but_for_null_lists=ok[1], of=len(V), error=why)
            if JARS:
                from spark import session
                s = session(S.url, d, JARS); s.sql("create namespace c.x"); s.sql(f"call c.system.register_table('x.t', '{loc_}')"); ok = 0
                for i, w in enumerate(WANT):
                    a = s.sql(f"select * from c.x.t version as of 'capture-{i + 1}'").toArrow(); ok += fingerprint(lc, "a", types(lc, "a"), like=LIKE[i]) == w
                say(what="readers", reader="spark", right=ok, of=len(V)); s.stop()
        S.cmd("capture", "prune", "-keep", "1", ser); r = S.cmd("dataset", "changes", "-since", "1", ser, ok=False)
        say(what="expired base", refused="VersionExpired" in r.stderr, table_right=check(S.url, lambda i: f"iceberg_scan('{loc_}', snapshot_from_id={sn[i]})")[0], of=len(V)); S.stop()
