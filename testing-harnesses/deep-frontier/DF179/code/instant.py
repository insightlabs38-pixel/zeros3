"""usage: instant.py ZEROS3 WORKDIR N
An application of three parts writes without a pause: documents in a bucket, their index in PostgreSQL on a mounted file
tree, and the number of the last change on a volume. N times it is captured whole, and N times part by part in each of two
orders. Every capture is restored, PostgreSQL recovers from it, and the parts are compared."""
import atexit, collections, concurrent.futures, hashlib, json, os, random, subprocess, sys, threading, time
from lab import *

z, work, n = sys.argv[1], sys.argv[2], int(sys.argv[3])
own(work)
store, mnt, sock = work + "/store", own(work + "/mnt"), own(work + "/sock")
tree = json.loads(offline(z, "tree", "create", "-store", store))["tree"]
srv = Server(z, store, 9179, [(mnt, "tree:" + tree)])
data = mnt + "/pg"
pg_init(data)
pg_start(data, sock, work + "/pg.log")
atexit.register(lambda: os.path.exists(data + "/postmaster.pid") and pg_stop(data))
s3 = srv.client()
s3.call("PUT", "/docs")
vol = json.loads(srv.cli("volume", "create", "-endpoint", srv.url, "-size", "64M")[0])["volume"]
h = json.loads(s3.call("POST", "/_zeros3/v1/volume/open", json.dumps({"volume": vol, "mode": "write"}).encode()))["handle"]
db = PgSession(sock)
db.run("CREATE TABLE docs(key text primary key, sha text not null); CREATE TABLE last(n bigint); INSERT INTO last VALUES (0)")
subprocess.run([PG + "pgbench", "-h", sock, "-U", "postgres", "-i", "-s", "2", "-q", "postgres"], check=True, capture_output=True)

stop, lat, when = threading.Event(), [], []
err = []


def app():
    try:
        rng, keys = random.Random(179), collections.deque()
        i = 0
        while not stop.is_set():
            i += 1
            t = time.monotonic()
            body = rng.randbytes(rng.choice([300, 4000, 60000]))
            k = f"d{i:07d}"
            s3.call("PUT", "/docs/in/" + k, body)  # the document, then the row that names it
            db.run(f"BEGIN; INSERT INTO docs VALUES ('{k}', '{hashlib.sha256(body).hexdigest()}'); UPDATE last SET n = {i}; COMMIT")
            s3.call("PUT", "/_zeros3/v1/volume/write", i.to_bytes(8, "big"), {"handle": h, "offset": 4096})
            keys.append(k)
            if len(keys) > 30:  # the row, then the document it named
                k = keys.popleft()
                db.run(f"DELETE FROM docs WHERE key = '{k}'")
                s3.call("DELETE", "/docs/in/" + k)
            lat.append((t, time.monotonic() - t))
    except Exception as e:
        err.append(e)


bench = subprocess.Popen([PG + "pgbench", "-h", sock, "-U", "postgres", "-c", "2", "-T", "100000", "postgres"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
th = threading.Thread(target=app)
th.start()
parts = {"docs": "docs=s3://docs/in", "pg": "pg=tree:" + tree, "vol": "vol=volume:" + vol}
series, taken = {}, []


def take(name, members):
    t = time.monotonic()
    try:
        return taking(name, members)
    finally:
        when.append((t, time.monotonic()))


def taking(name, members):
    if name not in series:
        r, t = srv.capture("create", "-name", name, *members)
        series[name] = r["series"]
        return r, t
    return srv.capture("take", series[name])


time.sleep(1)
for i in range(n):
    for arm in random.Random(i).sample(["capture", "docs first", "docs last"], 3):
        if arm == "capture":
            r, t = take("all", list(parts.values()))
            taken.append((arm, [r], t))
        else:
            rs, t = [], 0
            for p in ("docs", "vol", "pg") if arm == "docs first" else ("pg", "vol", "docs"):
                r, dt = take(p, [parts[p]])
                rs.append(r)
                t += dt
            taken.append((arm, rs, t))
        time.sleep(0.15)
stop.set()
th.join()
bench.terminate()
bench.wait()
db.close()
pg_stop(data)
s3.call("POST", "/_zeros3/v1/volume/close", b"", {"handle": h})
srv.stop()
if err:
    raise err[0]


def check(j):
    i, (arm, recs, t) = j
    out = work + f"/r{i}"
    os.makedirs(out)
    d, wrong = {}, []
    for k, r in enumerate(recs):
        offline_root = subprocess.run([z, "capture", "restore", "-store", store, "-owners", "-out", f"{out}/{k}", f"{r['series']}@{r['generation']}"], capture_output=True, text=True)
        if offline_root.returncode:
            raise RuntimeError(offline_root.stderr)
        for m in r["members"]:
            d[m["name"]] = f"{out}/{k}/{m['name']}"
    pg, sk = d["pg"] + "/pg", own(out + "/s")
    os.chmod(out, 0o755)
    if os.path.exists(pg + "/postmaster.pid"):
        os.remove(pg + "/postmaster.pid")
    os.chown(out, USER.pw_uid, USER.pw_gid)
    pg_start(pg, sk, out + "/log")
    q = PgSession(sk)
    rows = dict(r.split("|") for r in q.run("SELECT key, sha FROM docs"))
    last = int(q.run("SELECT n FROM last")[0])
    sums = q.run("SELECT (SELECT sum(abalance) FROM pgbench_accounts) = (SELECT sum(delta) FROM pgbench_history)")
    q.close()
    pg_stop(pg, "immediate")
    lost = 0
    for k, sha in rows.items():
        try:
            lost += hashlib.sha256(open(d["docs"] + "/" + k, "rb").read()).hexdigest() != sha
        except FileNotFoundError:
            lost += 1
    with open(d["vol"] + ".img", "rb") as f:
        f.seek(4096)
        v = int.from_bytes(f.read(8), "big")
    if lost:
        wrong.append(f"{lost} rows without their document")
    if not last - 1 <= v <= last:
        wrong.append(f"volume at {v}, database at {last}")
    if sums not in (["t"], [""]):
        wrong.append(f"pgbench {sums}")
    shutil.rmtree(out)
    return arm, t, recs, wrong


res = collections.defaultdict(list)
with concurrent.futures.ThreadPoolExecutor(4) as ex:
    for arm, t, recs, wrong in ex.map(check, enumerate(taken)):
        res[arm].append((t, recs, wrong))
near = sorted(d for t, d in lat if any(t < b and t + d > a for a, b in when))
far = sorted(d for t, d in lat if not any(t < b and t + d > a for a, b in when))
for w, l in (("while a capture runs", near), ("otherwise", far)):
    print(f"changes {w}: {len(l)}, p50 {l[len(l)//2]*1e3:.1f}, p90 {l[len(l)*9//10]*1e3:.1f}, max {l[-1]*1e3:.1f} ms")
print(f"{len(lat)} changes by the application, median {sorted(x for _, x in lat)[len(lat)//2]*1e3:.1f} ms each")
for arm, l in sorted(res.items()):
    ts = sorted(t for t, _, _ in l)
    ps = sorted(r["pause_us"] for _, rs, _ in l for r in rs if "pause_us" in r)
    bad = [w for _, _, w in l if w]
    print(json.dumps({"arm": arm, "taken": len(l), "inconsistent": len(bad), "examples": bad[:3], "seconds_p50": round(ts[len(ts)//2], 4), "seconds_max": round(ts[-1], 4),
                      "pause_us_p50": ps[len(ps)//2], "pause_us_max": ps[-1], "tries": max(r.get("tries", 0) for _, rs, _ in l for r in rs)}))
