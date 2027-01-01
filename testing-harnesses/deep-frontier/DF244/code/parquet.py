"""Typed collection against a Parquet file per generation with native column selection (16ze2), one server, the same rows over HTTP.
parquet.py Z WORK IN TABLE COLUMNS KEYTYPE   (run with a Python that has pyarrow, boto3; TABLE: taxi or co2, a prepared .jsonl)"""
import sys, os, json, time, statistics, random, io, subprocess, glob, urllib.parse, hashlib, atexit
import boto3, botocore.config, botocore.auth, botocore.awsrequest, botocore.credentials, requests
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.json as pj
Z, W, IN, T, COLS = sys.argv[1:6]; COLS = COLS.split(",")
KEY, SEC, PORT = "testkey", "testsecret0123456789", 19444
ENV = dict(os.environ, AWS_ACCESS_KEY_ID=KEY, AWS_SECRET_ACCESS_KEY=SEC, AWS_REGION="us-east-1"); URL = f"http://127.0.0.1:{PORT}"
os.makedirs(W)
p = subprocess.Popen([Z, "serve", "-store", W + "/S", "-addr", f"127.0.0.1:{PORT}"], env=ENV, stdout=open(W + "/log", "w"), stderr=subprocess.STDOUT); atexit.register(p.kill)
s3 = boto3.client("s3", endpoint_url=URL, aws_access_key_id=KEY, aws_secret_access_key=SEC, region_name="us-east-1", config=botocore.config.Config(s3={"addressing_style": "path"}))
for _ in range(300):
    try: s3.list_buckets(); break
    except Exception: time.sleep(.03)
cli = lambda *a: subprocess.run([Z, *a[:2], "-endpoint", URL, *a[2:]], env=ENV, capture_output=True, text=True, check=True).stdout
def disk(): return sum(os.stat(f).st_size for f in glob.glob(W + "/S/**/*", recursive=True) if os.path.isfile(f) and not os.path.relpath(f, W + "/S").startswith("tmp/"))
ses = requests.Session(); cred = botocore.credentials.Credentials(KEY, SEC)
def call(path, q):
    u = URL + path + "?" + urllib.parse.urlencode(q, quote_via=urllib.parse.quote); r = botocore.awsrequest.AWSRequest("GET", u, headers={"x-amz-content-sha256": hashlib.sha256(b"").hexdigest()})
    botocore.auth.S3SigV4Auth(cred, "s3", "us-east-1").add_auth(r); x = ses.get(u, headers=dict(r.headers)); assert x.status_code == 200, x.text[:300]; return x.content
rows = [json.loads(l) for l in open(f"{IN}/{T}.jsonl")][:100000]; schema = json.load(open(f"{IN}/{T}.schema.json"))
kinds = {"int32": pa.int32(), "int64": pa.int64(), "float64": pa.float64(), "text": pa.string(), "timestamp": pa.string()}
ps = pa.schema([(f["name"], kinds[f["type"]]) for f in schema["fields"]])
rows.sort(key=lambda r: tuple(r[k] for k in schema["key"])); s3.create_bucket(Bucket="b"); rnd = random.Random(1)
id_ = json.loads(cli("typed", "create", f"{IN}/{T}.schema.json"))["id"]
def file(rs):
    b = io.BytesIO(); pq.write_table(pa.Table.from_pylist(rs, ps), b, compression="zstd", row_group_size=20000); return b.getvalue()
grew = {"typed": [], "parquet": []}; took = {"typed": [], "parquet": []}
for g in range(12):
    ids = range(len(rows)) if g == 0 else rnd.sample(range(len(rows)), 20); num = next(f["name"] for f in schema["fields"] if f["type"] == "float64" and f["name"] in COLS)
    if g:
        for i in ids: rows[i] = dict(rows[i], **{num: round(rnd.random() * 100, 2)})
    open(W + "/c.jsonl", "w").write("".join(json.dumps(rows[i]) + "\n" for i in ids))
    for arm in ("typed", "parquet"):
        d, t = disk(), time.time()
        if arm == "typed": cli("typed", "load", id_, W + "/c.jsonl", "-batch", "100000")
        else: s3.put_object(Bucket="b", Key=f"g{g:03d}/t.parquet", Body=file(rows))
        took[arm].append(time.time() - t); grew[arm].append(disk() - d)
last = file(rows); m = pq.ParquetFile(io.BytesIO(last)).metadata
col = sum(m.row_group(g).column(c).total_compressed_size for g in range(m.num_row_groups) for c in range(m.num_columns) if m.row_group(g).column(c).path_in_schema in COLS)
print(f"== {T}: {len(rows)} rows, {len(ps)} fields, columns {COLS}; Parquet zstd file {len(last)} B, these columns {col} B")
print("load: " + ", ".join(f"{a} {took[a][0]:.2f} s, {grew[a][0]} B" for a in grew) + " (typed: JSON and a process per load)")
print("20 rows changed, median: " + ", ".join(f"{a} grew {int(statistics.median(grew[a][1:]))} B in {statistics.median(took[a][1:]) * 1e3:.0f} ms" for a in grew))
def med(fn, n=5):
    t = []
    for _ in range(n): a = time.time(); x = fn(); t.append(time.time() - a)
    return statistics.median(t) * 1e3, x
def typed_all():
    out, after = [], None; n = 0
    while True:
        r = json.loads(call("/_zeros3/v1/records/typed/scan", {"id": id_, "q": json.dumps({"fields": COLS, **({"after": after} if after else {})})})); out += r["rows"]; after = r.get("next")
        if not after: return out
v = json.loads(cli("view", "open", "-columns", ",".join(COLS), "t=s3://b/g011")); open(W + "/view.json", "w").write(json.dumps(v))
b, pre = v["bucket"], v.get("prefix", "")
keys = [o for o in s3.list_objects_v2(Bucket=b)["Contents"] if o["Key"].endswith(".parquet")]
sel = lambda: [pq.read_table(io.BytesIO(s3.get_object(Bucket=b, Key=o["Key"])["Body"].read())) for o in keys]
t1, a = med(typed_all); t2, x = med(sel); t3, _ = med(lambda: pq.read_table(io.BytesIO(s3.get_object(Bucket="b", Key="g011/t.parquet")["Body"].read()), columns=COLS))
py = [r for t in x for r in t.to_pylist()]
assert len(py) == len(a) and all({k: z for k, z in r.items()} == q for r, q in zip(py, a)), "the two projections differ"
print(f"two columns of every row, equal in both: typed {t1:.0f} ms (JSON rows); selection {sum(o['Size'] for o in keys)} B in {t2:.0f} ms (Arrow); whole file {t3:.0f} ms")
k = schema["key"]; pick = [rows[rnd.randrange(len(rows))] for _ in range(200)]; it = iter(pick * 9)
def one(): r = next(it); return call("/_zeros3/v1/records/typed/get", {"id": id_, "q": json.dumps({"keys": [[r[c] for c in k]], "fields": COLS})})
t4, _ = med(one, 200)
import pyarrow.compute as pc
def scan1():
    r = next(it); q = pq.read_table(io.BytesIO(s3.get_object(Bucket="b", Key="g011/t.parquet")["Body"].read()), columns=COLS + k, filters=[(c, "=", r[c]) for c in k]); assert q.num_rows == 1
t5, _ = med(scan1, 15)
print(f"one row by key: typed {t4:.2f} ms; Parquet with filters {t5:.0f} ms")
