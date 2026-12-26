# The held-out runs (HOLDOUT.md). usage: holdout.py prepare | probe | set1 ROUND | set2      (in a scratch directory with lib.py, z3 (the engine), pin, held/)
from lib import *
import sys, glob, re, io, pyarrow as pa, pyarrow.parquet as pq
H = S + "/held"
def out(**k): print(json.dumps(k), flush=True); open(H + "/held.jsonl", "a").write(json.dumps(k) + "\n")
def size(d):
    n = 0
    for r, _, f in os.walk(d):
        for x in f:
            try: n += os.stat(os.path.join(r, x)).st_size
            except FileNotFoundError: pass
    return n
def ms(f):
    t = time.time(); r = f(); return (time.time() - t) * 1000, r
med = lambda l: sorted(l)[len(l) // 2]
if sys.argv[1] == "prepare":
    q = duckdb.connect()
    for f in sorted(glob.glob(H + "/yellow_*.parquet")):
        m = f[-15:-8]; print(m, q.execute(f"select column_name||' '||column_type from (describe select * from '{f}')").fetchall())
        q.execute(f"COPY (select *, strftime(tpep_pickup_datetime,'%Y-%m-%d') as day_ from '{f}' order by tpep_pickup_datetime) TO '{H}/days/{m}' (FORMAT parquet, PARTITION_BY (day_), OVERWRITE_OR_IGNORE)")
    sys.exit()
def days(conformed=True):
    root = H + ("/conformed/" if conformed else "/days/")
    l = [(p.split("/")[-3], p.split("day_=")[1][:10], p) for p in glob.glob(root + "*/day_=*/*.parquet")]
    return sorted(l)
if sys.argv[1] == "probe":  # expectation 6: files of all months as they are
    s = Srv(9401, "probe"); s.fs.mkdir("in"); first = {}
    for m, d, p in days(False): first.setdefault(m, []).append((d, p))
    T = None
    for m, l in first.items():
        d, p = next(x for x in l if x[0].startswith(m)); s.fs.put(p, f"in/{m}.parquet")
        if not T: T = s.z("table", "create", "-partition", "day(tpep_pickup_datetime)", f"s3://in/{m}.parquet")["table"]; continue
        for flags in ([], ["-merge-schema"]):
            r = subprocess.run([s.bin, "table", "add", "-endpoint", s.ep, *flags, T, f"s3://in/{m}.parquet"], capture_output=True, text=True)
            out(probe=m, flags=flags, ok=r.returncode == 0, message=(r.stderr or r.stdout)[:400])
            if r.returncode == 0: break
    # what is refused is written anew with the columns and types of the first month
    q = duckdb.connect(); f0 = first[sorted(first)[0]][0][1]
    c0 = q.execute(f"describe select * from '{f0}'").fetchall()
    for m, d, p in days(False):
        o = p.replace("/days/", "/conformed/"); os.makedirs(os.path.dirname(o), exist_ok=True)
        have = {x[0].lower(): x[0] for x in q.execute(f"describe select * from '{p}'").fetchall()}
        q.execute(f"COPY (select {', '.join(chr(34)+have[n.lower()]+chr(34)+'::'+t+' as '+chr(34)+n+chr(34) for n, t, *_ in c0)} from '{p}') TO '{o}' (FORMAT parquet)")
    sys.exit()
def snapshot(s):  # a request signed as any other
    import urllib.request
    from botocore.auth import S3SigV4Auth; from botocore.awsrequest import AWSRequest; from botocore.credentials import Credentials
    r = AWSRequest("POST", s.ep + "/_zeros3/v1/snapshot/create", data=b'{"bucket":"in"}'); S3SigV4Auth(Credentials(A, K), "s3", "us-east-1").add_auth(r)
    return urllib.request.urlopen(urllib.request.Request(r.url, data=r.data, headers=dict(r.headers), method="POST")).read()
def rows(q, sql):
    c = [x[0] for x in q.execute(f"describe select * from {sql}").fetchall()]
    return q.execute(f"select count(*), sum(hash({', '.join(chr(34)+x+chr(34) for x in sorted(c))})::hugeint)::varchar from {sql}").fetchall()[0]
def one_day(s, sql, day):  # a connection of its own; requests and bytes as DuckDB counts them
    q = s.duck(); q.execute("SET enable_external_file_cache=false; SET parquet_metadata_cache=false") if True else None
    text = f"select count(*), sum(total_amount) from {sql} where tpep_pickup_datetime >= '{day} 00:00:00' and tpep_pickup_datetime < '{day} 00:00:00'::timestamp + interval 1 day"
    t, r = ms(lambda: q.execute(text).fetchall())
    e = "".join(x[1] for x in s.duck().execute("explain analyze " + text).fetchall())
    g = re.search(r"in: ([\d.]+) (\w+)", e); n = re.search(r"#GET: (\d+)", e); h = re.search(r"#HEAD: (\d+)", e)
    b = float(g[1]) * {"bytes": 1, "KiB": 1024, "MiB": 1 << 20, "KB": 1e3, "MB": 1e6}[g[2]] if g else -1
    return t, r, b, int(n[1]) if n else -1, int(h[1]) if h else -1
if sys.argv[1] == "set1":
    rnd = int(sys.argv[2]); all_ = days(); months = sorted({m for m, _, _ in all_})
    base = [x for x in all_ if x[0] in months[:3]]; later = [x for x in all_ if x[0] in months[3:]]
    single = [x for x in later if x[1].startswith(x[0])][:60]; rest = [x for x in later if x not in single]
    key = lambda x: f"{x[0]}/{x[1]}.parquet"
    once = [x for x in base if x[1].startswith(x[0]) and sum(y[1] == x[1] for y in all_) == 1]  # pyiceberg deletes by filter, so the day must be in one file
    re_, gone = once[5:55:5], once[60:65]
    local = duckdb.connect()
    os.makedirs(H + "/re", exist_ok=True)
    for x in re_:
        o = f"{H}/re/{x[1]}.parquet"
        if not os.path.exists(o): local.execute(f"COPY (select * from '{x[2]}' order by total_amount, tpep_pickup_datetime) TO '{o}' (FORMAT parquet)")
    def src(l): return "read_parquet([" + ",".join(f"'{p}'" for p in l) + "])"
    arms = ["L", "P", "T"]; arms = arms[rnd % 3:] + arms[:rnd % 3]
    for arm in arms:
        s = Srv(9410 + rnd, f"arm{arm}", "z3" if arm == "T" else "pin"); s.fs.mkdir("in"); q = s.duck()
        put = lambda l: [s.fs.put(p, "in/d/" + k) for k, p in l]
        state = {}; states = []; t = None
        def change(kind, add, remove, tag=None):
            put([(k, p) for k, p in add]); before = size(s.store)
            if arm == "T":
                a = [f"s3://in/d/{k}" for k, _ in add]
                if kind == "create": f = lambda: s.z("table", "create", "-partition", "day(tpep_pickup_datetime)", *a)
                elif remove: f = lambda: s.z("table", "replace", *(x for k in remove for x in ("-remove", T["path"][k])), T["id"], *a)
                else: f = lambda: s.z("table", "add", T["id"], *a)
                w, r = ms(f); T["id"] = r["table"]; T["meta"] = r["metadata"]; snap = r["snapshot_id"]
            elif arm == "P":
                def f():
                    global tab
                    if kind == "create":
                        from pyiceberg.catalog.sql import SqlCatalog; from pyiceberg.transforms import DayTransform
                        db = f"{H}/cat{rnd}.db"; os.path.exists(db) and os.remove(db)
                        s.fs.mkdir("wh"); c = SqlCatalog("c", uri="sqlite:///" + db, warehouse="s3://wh/w", **s.props); c.create_namespace("n")
                        sch = pa.schema([x.with_nullable(True) for x in pq.read_schema(add[0][1])]); tab = c.create_table("n.t", schema=sch)
                        with tab.update_spec() as u: u.add_field("tpep_pickup_datetime", DayTransform(), "d")
                    with tab.transaction() as x:
                        if remove:
                            from pyiceberg.expressions import And, GreaterThanOrEqual, LessThan, Or
                            import datetime as dt
                            for k in remove:
                                d = k.split("/")[1][:10]; e = (dt.date.fromisoformat(d) + dt.timedelta(days=1)).isoformat()
                                x.delete(And(GreaterThanOrEqual("tpep_pickup_datetime", d + "T00:00:00"), LessThan("tpep_pickup_datetime", e + "T00:00:00")))
                        if add: x.add_files([f"s3://in/d/{k}" for k, _ in add])
                w, _ = ms(f); snap = tab.current_snapshot().snapshot_id
            else:
                def f():
                    for k in remove: s.fs.rm("in/d/" + k)
                    return snapshot(s)
                w, r = ms(f); snap = 0
            grown = size(s.store) - before
            for k in remove: state.pop(k)
            for k, p in add: state[k] = p
            if arm == "T":
                for x in s.z("table", "files", T["id"])["files"]:
                    b = x["path"].split("/")[-1].rsplit("-", 1)[0]; d = x["path"].split("day=")[1][:10] if "day=" in x["path"] else ""
                T["path"] = {}
                fs_ = s.z("table", "files", T["id"])["files"]
                bysize = {}
                for x in fs_: bysize.setdefault((x["size"], x["records"]), []).append(x["path"])
                for k, p in state.items():
                    sz = os.path.getsize(p); c = [y for (n, _), l in bysize.items() if n == sz for y in l if k.split("/")[1][:10] in y]
                    T["path"][k] = c[0] if len(c) == 1 else next(y for y in c if y not in T["path"].values())
            states.append((snap, dict(state))); return w, grown
        T = {}
        w, g = change("create", [(key(x), x[2]) for x in base], []); res = {"round": rnd, "arm": arm, "files": len(all_), "create_ms": w, "create_kb": g / 1e3}
        l = [change("add", [(key(x), x[2])], []) for x in single]; res["add_ms"] = med([x[0] for x in l]); res["add_kb"] = med([x[1] for x in l]) / 1e3; res["add_ms_max"] = max(x[0] for x in l)
        l = [change("replace", [("re/" + x[1] + ".parquet", f"{H}/re/{x[1]}.parquet")], [key(x)]) for x in re_]; res["replace_ms"] = med([x[0] for x in l]); res["replace_kb"] = med([x[1] for x in l]) / 1e3
        l = [change("remove", [], [key(x)]) for x in gone]; res["remove_ms"] = med([x[0] for x in l]); res["remove_kb"] = med([x[1] for x in l]) / 1e3
        if arm == "T": s.z("table", "tag", T["id"], "keep")
        if arm == "P":
            with tab.manage_snapshots() as u: u.create_tag(tab.current_snapshot().snapshot_id, "keep")
        kept = states[-1]
        w, g = change("rest", [(key(x), x[2]) for x in rest], []); res["rest_ms"], res["rest_kb"] = w, g / 1e3
        meta = lambda: T["meta"] if arm == "T" else tab.metadata_location
        sql = lambda snap=None: "read_parquet('s3://in/d/**/*.parquet')" if arm == "L" else f"iceberg_scan('{meta()}'" + (f", snapshot_from_id={snap}" if snap else "") + ")"
        if arm != "L":
            assert rows(q, sql()) == rows(local, src(state.values())), (rows(q, sql()), rows(local, src(state.values()))); n = 1
            if rnd == 0 or arm == "T":
                for snap, st in states[-13:-2]: assert rows(q, sql(snap)) == rows(local, src(st.values())), snap; n += 1
            res["states_equal"] = n
            m0 = f"tree-{T['id']}/metadata" if arm == "T" else "/".join(meta()[5:].split("/")[:-1]); res["metadata_files"] = len(s.fs.find(m0)); res["metadata_kb"] = sum(s.fs.du(m0, total=False).values()) / 1e3
        qs = [one_day(s, sql(), f"2023-03-{d:02}") for d in (7, 14, 21, 28, 30)]
        want = [local.execute(f"select count(*), sum(total_amount) from {src(state.values())} where tpep_pickup_datetime >= '2023-03-{d:02}' and tpep_pickup_datetime < '2023-03-{d:02}'::timestamp + interval 1 day").fetchall() for d in (7, 14, 21, 28, 30)]
        assert [x[1][0][0] for x in qs] == [x[0][0] for x in want]
        res["query_ms"], res["query_kb"], res["query_gets"], res["query_heads"] = med([x[0] for x in qs]), med([x[2] for x in qs]) / 1e3, med([x[3] for x in qs]), med([x[4] for x in qs])
        # the end: one snapshot and the tag stay
        if arm == "T":
            w, r = ms(lambda: s.z("table", "expire", "-keep", "1", "-keep-generations", "1", T["id"])); T["meta"] = r["metadata"]; res["expire_ms"] = w; res["expired"] = r["snapshots_expired"]
            c = s.z("table", "check", "-deep", T["id"]); assert not c.get("problems") and not c.get("unused"), c
            s.fs.rm("in/d", recursive=True)
        elif arm == "P":
            ids = {tab.current_snapshot().snapshot_id, kept[0]}
            def f(): tab.maintenance.expire_snapshots().by_ids([x.snapshot_id for x in tab.metadata.snapshots if x.snapshot_id not in ids]).commit()
            w, _ = ms(f); tab.refresh(); res["expire_ms"] = w; used = {meta()[5:]}
            for x in tab.metadata.snapshots:
                used.add(x.manifest_list[5:])
                for m in x.manifests(tab.io):
                    used.add(m.manifest_path[5:]); used |= {e.data_file.file_path[5:] for e in m.fetch_manifest_entry(tab.io)}
            for b in ("in", "wh"):
                for f in s.fs.find(b):
                    if f not in used: s.fs.rm(f)
        if arm != "L":
            assert rows(q, sql()) == rows(local, src(state.values())) and rows(q, sql(kept[0])) == rows(local, src(kept[1].values()))
            s.stop()
            for b in ("in", "wh")[: 1 + (arm == "P")]: subprocess.run([s.bin, "versions", "prune", "-store", s.store, "-bucket", b, "-keep-last", "0", "-apply"], check=True, capture_output=True)
            for c in (["gc", "-apply"], ["repack", "-max-live-percent", "100", "-apply"], ["gc", "-apply"]): subprocess.run([s.bin, c[0], "-store", s.store, *c[1:]], check=True, capture_output=True)
            res["end_mb"] = size(s.store) / 1e6; s.start(); q = s.duck()
            assert rows(q, sql(kept[0])) == rows(local, src(kept[1].values())) and rows(q, sql()) == rows(local, src(state.values())); res["after_gc_equal"] = True
        s.stop(); out(**res)
if sys.argv[1] == "set2":
    s = Srv(9420, "set2"); s.fs.mkdir("in"); fs_ = sorted(glob.glob(H + "/ghcn/*.parquet")); q = duckdb.connect()
    for f in fs_: s.fs.put(f, "in/" + os.path.basename(f))
    el = lambda f: os.path.basename(f)[:-8]
    c = q.execute(f"describe select * from read_parquet('{fs_[0]}', hive_partitioning=false)").fetchall(); print(c)
    first = s.z("table", "create", "-dry-run", f"s3://in/{el(fs_[0])}.parquet"); ident = {"DATE": "string"}
    schema = {"type": "struct", "fields": [{"id": 0, "name": n, "required": False, "type": {"VARCHAR": "string", "BIGINT": "long", "INTEGER": "int", "DOUBLE": "double", "FLOAT": "float", "DATE": "date"}[t]} for n, t, *_ in c]}
    if not any(n == "ELEMENT" for n, *_ in c): schema["fields"].append({"id": 0, "name": "ELEMENT", "required": False, "type": "string"})
    open(H + "/schema.json", "w").write(json.dumps(schema))
    T = s.z("table", "create", "-schema", H + "/schema.json", "-partition", "ELEMENT")["table"]
    ch = {"add": [{"from": {"bucket": "in", "key": el(f) + ".parquet"}, "partition": {"ELEMENT": el(f)}} for f in fs_]}
    w, r = ms(lambda: s.z("table", "commit", T, "-", input=json.dumps(ch))); res = {"set": 2, "files": len(fs_), "add_ms": w, "manifests": r["manifests_written"], "metadata_kb": r["metadata_bytes"] / 1e3}
    f1 = s.z("table", "files", "-where", "ELEMENT=TMAX", T); res["tmax_files"] = len(f1["files"]); res["plan"] = f1["plan"]
    want = dict(q.execute("select regexp_extract(filename, '([A-Z0-9]+).parquet', 1), count(*) from read_parquet([" + ",".join(f"'{f}'" for f in fs_) + "], filename=true, hive_partitioning=false) group by 1").fetchall())
    r = s.z("table", "remove", "-where", "ELEMENT=" + el(fs_[1]), T); want.pop(el(fs_[1])); F = s.z("table", "fork", T)
    for who, m in (("table", r["metadata"]), ("fork", F["metadata"])):
        d = dict(s.duck().execute(f"select ELEMENT, count(*) from iceberg_scan('{m}') group by 1").fetchall()); res[who + "_duckdb_equal"] = d == want
        if d != want: res[who + "_duckdb_got"] = str(d)[:200]
        try:
            a = s.ice(m).scan().to_arrow(); g = a.group_by("ELEMENT").aggregate([("ELEMENT", "count")]).to_pylist(); res[who + "_pyiceberg_equal"] = {x["ELEMENT"]: x["ELEMENT_count"] for x in g} == want
            if who == "table": res["pyiceberg_got"] = str(g)[:160]
        except Exception as e: res[who + "_pyiceberg"] = str(e)[:300]
    c = s.z("table", "check", "-deep", T); res["problems"] = c.get("problems"); out(**res)
