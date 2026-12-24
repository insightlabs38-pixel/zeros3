"""Lab helpers of DF172 (after F52's zs.py): signed requests with example credentials, servers, stats."""
import hashlib, json, os, subprocess, time, urllib.request, urllib.error, sys
AK, SK = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
WORK = os.environ.get("DF172_WORK", os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ENV = {k: v for k, v in os.environ.items() if not k.startswith("AWS_") and "proxy" not in k.lower()}
ENV.update(AWS_ACCESS_KEY_ID=AK, AWS_SECRET_ACCESS_KEY=SK, AWS_REGION="us-east-1", AWS_EC2_METADATA_DISABLED="true")
OP = urllib.request.build_opener(urllib.request.ProxyHandler({}))
def signed(method, url, body=b"", headers=None):
    import botocore.auth, botocore.awsrequest, botocore.credentials
    req = botocore.awsrequest.AWSRequest(method=method, url=url, data=body, headers=headers or {})
    req.headers["x-amz-content-sha256"] = hashlib.sha256(body).hexdigest()
    botocore.auth.SigV4Auth(botocore.credentials.Credentials(AK, SK), "s3", "us-east-1").add_auth(req)
    r = urllib.request.Request(url, data=body if method not in ("GET", "HEAD") else None, method=method, headers=dict(req.headers))
    try:
        with OP.open(r, timeout=600) as resp: return resp.status, resp.headers, resp.read()
    except urllib.error.HTTPError as e: return e.code, e.headers, e.read()
def ok(r, want=(200, 206)):
    assert r[0] in want, (r[0], r[2][:300]); return r
def put(ep, key, data): return ok(signed("PUT", f"{ep}/{key}", data))[1]
def get(ep, key, rng=None): return ok(signed("GET", f"{ep}/{key}", headers={"Range": rng} if rng else None))[2]
def put_multipart(ep, key, data, part, order=None, workers=1):
    from concurrent.futures import ThreadPoolExecutor
    uid = ok(signed("POST", f"{ep}/{key}?uploads"))[2].split(b"<UploadId>")[1].split(b"</UploadId>")[0].decode()
    offs = list(enumerate(range(0, len(data), part), 1))
    def one(x):
        i, off = x
        return i, ok(signed("PUT", f"{ep}/{key}?partNumber={i}&uploadId={uid}", data[off:off + part]))[1]["ETag"]
    with ThreadPoolExecutor(workers) as ex: parts = list(ex.map(one, offs))
    xml = "<CompleteMultipartUpload>" + "".join(f"<Part><PartNumber>{i}</PartNumber><ETag>{e}</ETag></Part>" for i, e in parts) + "</CompleteMultipartUpload>"
    ok(signed("POST", f"{ep}/{key}?uploadId={uid}", xml.encode()))
def serve(arm, store, port, extra=(), env=None):
    e = dict(ENV); e.update(env or {})
    log = open(f"{WORK}/logs/{os.path.basename(store)}-{port}.log", "a")
    p = subprocess.Popen([f"{WORK}/bin/{arm}", "serve", "-store", store, "-addr", f"127.0.0.1:{port}", "-access-key", AK, "-secret-key", SK, *extra], stdout=log, stderr=log, env=e)
    for _ in range(400):
        try: OP.open(f"http://127.0.0.1:{port}/", timeout=1)
        except urllib.error.HTTPError: return p
        except Exception: time.sleep(0.025)
    raise RuntimeError("server did not start")
def stop(p): p.terminate(); p.wait(timeout=120)
def run(arm, *args): return subprocess.run([f"{WORK}/bin/{arm}", *args], capture_output=True, text=True, env=ENV)
def stats(arm, store):
    r = run(arm, "stats", "-store", store, "-json"); assert r.returncode == 0, r.stderr
    return json.loads(r.stdout)
def du(path): return int(subprocess.run(["du", "-s", "-B1", path], capture_output=True, text=True).stdout.split()[0])
def cpu(pid):
    t = 0
    for x in os.listdir(f"/proc/{pid}/task"):
        try: t += int(open(f"/proc/{pid}/task/{x}/schedstat").read().split()[0])
        except (FileNotFoundError, ProcessLookupError): pass
    return t / 1e9
def rss(pid): return next(int(l.split()[1]) * 1024 for l in open(f"/proc/{pid}/status") if l.startswith("VmHWM"))
