"""Small lab helpers: signed requests to a ZeroS3 server with the lab example credentials, servers, stats."""
import hashlib, json, os, subprocess, time, urllib.request, urllib.error
AK, SK = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
WORK = "/home/user/work"
LABENV = {k: v for k, v in os.environ.items() if not k.startswith("AWS_")}
LABENV.update(AWS_ACCESS_KEY_ID=AK, AWS_SECRET_ACCESS_KEY=SK, AWS_REGION="us-east-1", AWS_EC2_METADATA_DISABLED="true")

def signed(method, url, body=b"", headers=None, stream=None):
    import botocore.auth, botocore.awsrequest, botocore.credentials
    creds = botocore.credentials.Credentials(AK, SK)
    req = botocore.awsrequest.AWSRequest(method=method, url=url, data=body, headers=headers or {})
    req.headers["x-amz-content-sha256"] = hashlib.sha256(body).hexdigest()
    botocore.auth.SigV4Auth(creds, "s3", "us-east-1").add_auth(req)
    r = urllib.request.Request(url, data=body if method not in ("GET", "HEAD") else None, method=method, headers=dict(req.headers))
    try:
        with urllib.request.urlopen(r, timeout=600) as resp:
            return resp.status, resp.headers, resp.read()
    except urllib.error.HTTPError as e:
        return e.code, e.headers, e.read()

def mb(ep, bucket):
    return signed("PUT", f"{ep}/{bucket}")

def put(ep, key, data, headers=None):
    st, h, b = signed("PUT", f"{ep}/{key}", data, headers)
    assert st == 200, (st, b[:300])
    return h

def put_multipart(ep, key, data, part=5 << 20):
    st, _, b = signed("POST", f"{ep}/{key}?uploads")
    assert st == 200, b
    uid = b.split(b"<UploadId>")[1].split(b"</UploadId>")[0].decode()
    parts = []
    for i, off in enumerate(range(0, len(data), part), 1):
        st, h, b = signed("PUT", f"{ep}/{key}?partNumber={i}&uploadId={uid}", data[off:off + part])
        assert st == 200, b
        parts.append((i, h["ETag"]))
    xml = "<CompleteMultipartUpload>" + "".join(f"<Part><PartNumber>{i}</PartNumber><ETag>{e}</ETag></Part>" for i, e in parts) + "</CompleteMultipartUpload>"
    st, h, b = signed("POST", f"{ep}/{key}?uploadId={uid}", xml.encode())
    assert st == 200, b
    return len(parts)

def get(ep, key, rng=None):
    st, h, b = signed("GET", f"{ep}/{key}", headers={"Range": rng} if rng else None)
    assert st in (200, 206), (st, b[:200])
    return b

def serve(binary, store, port, extra=(), env=None):
    e = dict(LABENV); e.update(env or {})
    log = open(f"{WORK}/logs/serve-{os.path.basename(store)}-{port}.log", "a")
    p = subprocess.Popen([binary, "serve", "-store", store, "-addr", f"127.0.0.1:{port}", "-access-key", AK, "-secret-key", SK, *extra],
                         stdout=log, stderr=log, env=e)
    for _ in range(200):
        try:
            urllib.request.urlopen(f"http://127.0.0.1:{port}/", timeout=1)
        except urllib.error.HTTPError:
            return p
        except Exception:
            time.sleep(0.05)
    raise RuntimeError("server did not start")

def stop(p):
    p.terminate(); p.wait(timeout=60)

def stats(binary, store):
    out = subprocess.run([binary, "stats", "-store", store, "-json"], capture_output=True, text=True, env=LABENV, check=True).stdout
    return json.loads(out)

def du(path):
    return int(subprocess.run(["du", "-sb", path], capture_output=True, text=True).stdout.split()[0])

def proc_cpu(pid):
    """CPU seconds of all live threads, from per-thread schedstat (nanoseconds)."""
    tot = 0
    for t in os.listdir(f"/proc/{pid}/task"):
        try: tot += int(open(f"/proc/{pid}/task/{t}/schedstat").read().split()[0])
        except (FileNotFoundError, ProcessLookupError): pass
    return tot / 1e9

def proc_io(pid):
    d = {}
    for l in open(f"/proc/{pid}/io"):
        k, v = l.split(":"); d[k] = int(v)
    return d

def proc_rss(pid):
    for l in open(f"/proc/{pid}/status"):
        if l.startswith("VmRSS") or l.startswith("VmHWM"):
            pass
    d = {}
    for l in open(f"/proc/{pid}/status"):
        if l.startswith(("VmRSS", "VmHWM")): k, v = l.split(":"); d[k] = int(v.split()[0]) * 1024
    return d
