"""Shared by the lab: a server, its commands, and readers that zeros3 has no part in."""
import atexit, json, os, shutil, subprocess, time, hashlib, socket
from urllib.parse import unquote
import boto3, duckdb, pyarrow as pa, pyarrow.parquet as pq, pyarrow.compute as pc
from botocore.config import Config

AK, SK = "ak", "secretkey"

class Server:
    def __init__(self, binary, store, port):
        self.z, self.store, self.port = binary, store, port
        self.url = f"http://127.0.0.1:{port}"
        self.env = dict(os.environ, AWS_ACCESS_KEY_ID=AK, AWS_SECRET_ACCESS_KEY=SK)
        self.start()
        self.s3 = boto3.client("s3", endpoint_url=self.url, aws_access_key_id=AK, aws_secret_access_key=SK, region_name="us-east-1",
                               config=Config(s3={"addressing_style": "path"}, retries={"max_attempts": 1}))
    def start(self):
        self.log = open(self.store + ".log", "ab")
        self.p = subprocess.Popen([self.z, "serve", "-store", self.store, "-addr", f"127.0.0.1:{self.port}", "-access-key", AK, "-secret-key", SK], stdout=self.log, stderr=self.log)
        atexit.register(lambda p=self.p: p.poll() is None and p.terminate())
        for _ in range(200):
            try:
                socket.create_connection(("127.0.0.1", self.port), 1).close(); return
            except OSError: time.sleep(.02)
        raise SystemExit("no server")
    def stop(self, kill=False):
        (self.p.kill if kill else self.p.terminate)(); self.p.wait()
    def cmd(self, *a, ok=True, where=True):
        a = list(a)
        n = 2 if a[0] in ("capture", "dataset", "view") else 1
        if where: a[n:n] = ["-endpoint", self.url]
        r = subprocess.run([self.z, *a], env=self.env, capture_output=True, text=True)
        if ok and r.returncode: raise RuntimeError(f"{a}: {r.stderr}")
        return r.stdout if ok else r
    def json(self, *a): return json.loads(self.cmd(*a))
    def cpu(self):
        f = open(f"/proc/{self.p.pid}/stat").read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
    def written(self):
        return int([l for l in open(f"/proc/{self.p.pid}/io") if l.startswith("write_bytes")][0].split()[1])
    def sync_dir(self, d, bucket, prefix):
        """Makes the prefix what the directory is, by plain S3 requests, unchanged files left alone."""
        have = {o["Key"][len(prefix):]: o["ETag"].strip('"') for pg in self.s3.get_paginator("list_objects_v2").paginate(Bucket=bucket, Prefix=prefix) for o in pg.get("Contents", [])}
        for r, _, fs in os.walk(d):
            for f in fs:
                p = os.path.join(r, f); k = os.path.relpath(p, d); b = open(p, "rb").read()
                if have.pop(k, None) != hashlib.md5(b).hexdigest(): self.s3.put_object(Bucket=bucket, Key=prefix + k, Body=b)
        for k in have: self.s3.delete_object(Bucket=bucket, Key=prefix + k)

def duck(url):
    c = duckdb.connect()
    c.execute("load iceberg; load httpfs")
    c.execute(f"create secret (type s3, key_id '{AK}', secret '{SK}', endpoint '{url.split('//')[1]}', url_style 'path', use_ssl false, region 'us-east-1')")
    return c

def props(url): return {"s3.endpoint": url, "s3.access-key-id": AK, "s3.secret-access-key": SK, "s3.region": "us-east-1", "s3.path-style-access": "true"}

def canon(t, cols):
    """Rows as a multiset, whatever types an engine reads widened or narrowed columns as."""
    def v(x):
        if x is None: return "~"
        if isinstance(x, float): return repr(x)
        if isinstance(x, list): return "[" + ",".join(map(v, x)) + "]"
        if isinstance(x, dict): return "{" + ",".join(k + ":" + v(x[k]) for k in sorted(x) if x[k] is not None) + "}"
        if hasattr(x, "tzinfo"): return x.replace(tzinfo=None).isoformat()
        return str(x)
    l = [t.column(c).to_pylist() if c in t.column_names else [None] * t.num_rows for c in cols]
    return sorted("|".join(v(x) for x in r) for r in zip(*l)) if cols else []

def digest(rows): return hashlib.sha256("\n".join(rows).encode()).hexdigest()

def truth(d, parts):
    """The rows of a directory of Parquet files, file by file: partition columns as text from the names."""
    ts = []
    for r, _, fs in os.walk(d):
        for f in sorted(fs):
            if not f.endswith(".parquet") or f[0] in "_.": continue
            p = os.path.join(r, f); t = pq.ParquetFile(p).read()
            for seg in os.path.relpath(r, d).split("/"):
                if "=" in seg:
                    k, x = seg.split("=", 1)
                    x = None if x == "__HIVE_DEFAULT_PARTITION__" else unquote(x)
                    if k not in t.column_names: t = t.append_column(k, pa.array([x] * t.num_rows, pa.string()))
            ts.append(t)
    return ts

def rows_of(ts, cols):
    out = []
    for t in ts: out += canon(t, cols)
    return sorted(out)
