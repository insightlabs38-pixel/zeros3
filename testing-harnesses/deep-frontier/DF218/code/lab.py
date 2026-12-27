"""Shared by the lab: a server, its commands, signed URLs, and consumers that zeros3 has no part in (boto3, tarfile, webdataset)."""
import atexit, hashlib, io, json, os, random, resource, socket, subprocess, sys, tarfile, time
import boto3, botocore.auth, botocore.awsrequest, botocore.credentials
from botocore.config import Config

AK, SK = "ak", "secretkey"
CREDS = botocore.credentials.Credentials(AK, SK)

class Server:
    def __init__(self, binary, store, port):
        self.z, self.store, self.port, self.url = binary, store, port, f"http://127.0.0.1:{port}"
        self.env = dict(os.environ, AWS_ACCESS_KEY_ID=AK, AWS_SECRET_ACCESS_KEY=SK)
        self.start()
        self.s3 = boto3.client("s3", endpoint_url=self.url, aws_access_key_id=AK, aws_secret_access_key=SK, region_name="us-east-1",
                               config=Config(s3={"addressing_style": "path"}, retries={"max_attempts": 1}))
    def start(self):
        self.log = open(self.store + ".log", "ab")
        self.p = subprocess.Popen([self.z, "serve", "-store", self.store, "-addr", f"127.0.0.1:{self.port}", "-access-key", AK, "-secret-key", SK], stdout=self.log, stderr=self.log)
        atexit.register(lambda p=self.p: p.poll() is None and p.terminate())
        for _ in range(500):
            try: socket.create_connection(("127.0.0.1", self.port), 1).close(); return
            except OSError: time.sleep(.02)
        raise SystemExit("no server")
    def stop(self): self.p.terminate(); self.p.wait()
    def cmd(self, *a, ok=True):
        a = list(a); n = 2 if a[0] in ("capture", "corpus", "tree", "dataset") else 1
        a[n:n] = ["-endpoint", self.url]
        r = subprocess.run([self.z, *a], env=self.env, capture_output=True)
        if ok and r.returncode: raise RuntimeError(f"{a}: {r.stderr.decode()}")
        return r.stdout if ok else r
    def json(self, *a): return json.loads(self.cmd(*a))
    def cpu(self):
        f = open(f"/proc/{self.p.pid}/stat").read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
    def rss(self): return int([l for l in open(f"/proc/{self.p.pid}/status") if l.startswith("VmRSS")][0].split()[1]) // 1024
    def written(self): return int([l for l in open(f"/proc/{self.p.pid}/io") if l.startswith("write_bytes")][0].split()[1])
    def disk(self): return int(subprocess.run(["du", "-sb", self.store], capture_output=True, text=True).stdout.split()[0])
    def sign(self, path, exp=7200):
        r = botocore.awsrequest.AWSRequest(method="GET", url=self.url + path)
        botocore.auth.S3SigV4QueryAuth(CREDS, "s3", "us-east-1", expires=exp).add_auth(r)
        return r.url

def wds_key(name):
    d, b = os.path.split(name); i = b.find(".")
    return (os.path.join(d, b[:i]) if d else b[:i], b[i + 1:].lower()) if i > 0 else (None, None)

def samples_of_tar(stream):
    """WebDataset's grouping by key, read with tarfile alone."""
    cur, key = None, None
    for m in tarfile.open(fileobj=stream, mode="r|*"):
        if not m.isreg(): continue
        k, e = wds_key(m.name)
        if k is None or "__" in m.name: continue
        data = stream_read(m, cur)
        if k != key:
            if cur: yield key, cur
            cur, key = {}, k
        cur[e] = data
    if cur: yield key, cur

_tf = None
def stream_read(m, cur): return _tf.extractfile(m).read()

def sample_id(parts):
    h = hashlib.sha256(b"zeros3-sample 1\n")
    for n in sorted(parts): h.update(f"{n}\n{len(parts[n])}\n".encode()); h.update(parts[n])
    return h.hexdigest()

def read_tar_samples(fileobj):
    """yields (key, parts) of a tar stream as WebDataset groups it."""
    global _tf
    t = tarfile.open(fileobj=fileobj, mode="r|*"); _tf = t
    cur, key = None, None
    for m in t:
        if not m.isreg(): continue
        k, e = wds_key(m.name)
        if k is None or "__" in m.name: continue
        data = t.extractfile(m).read()
        if k != key:
            if cur: yield key, cur
            cur, key = {}, k
        cur[e] = data
    if cur: yield key, cur

def peak_mb(): return resource.getrusage(resource.RUSAGE_SELF).ru_maxrss // 1024
