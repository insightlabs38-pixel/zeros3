"""Shared by the DF181 lab: servers on loopback, their CPU and bytes, and the counting relay."""
import atexit, datetime, hashlib, hmac, http.client, json, os, subprocess, sys, tempfile, time, urllib.parse, urllib.request

ENV = dict(os.environ, AWS_ACCESS_KEY_ID="AKIAZEROS3EXAMPLE01", AWS_SECRET_ACCESS_KEY="zeros3exampleSecretKeyForM1TestingOnly01",
           AWS_REGION="us-east-1", NO_PROXY="127.0.0.1")
PROXY = os.environ.get("COUNTPROXY", "/root/df181/countproxy")
TICK = os.sysconf("SC_CLK_TCK")


def spawn(cmd, log):
    p = subprocess.Popen(cmd, env=ENV, stdout=log, stderr=log)
    atexit.register(lambda: p.poll() is None and p.kill())
    return p


class Server:
    def __init__(self, z, store, port, *extra):
        self.z, self.store, self.port, self.url = z, store, port, f"http://127.0.0.1:{port}"
        self.p = spawn([z, "serve", "-store", store, "-addr", f"127.0.0.1:{port}", *extra], open(store + ".log", "ab"))
        self.relay, self.via = None, self.url
        for _ in range(1000):
            try:
                urllib.request.urlopen(self.url + "/")
            except urllib.error.HTTPError:
                return
            except OSError:
                time.sleep(0.01)
        sys.exit(open(store + ".log").read()[-2000:])

    def count(self, delay="0s"):
        """traffic to self.via is counted from now on"""
        self.relay = spawn([PROXY, "-listen", f"127.0.0.1:{self.port + 1000}", "-to", f"127.0.0.1:{self.port}", "-delay", delay], None)
        self.via = f"http://127.0.0.1:{self.port + 1000}"
        time.sleep(0.2)
        return self

    def stats(self):
        return json.load(urllib.request.urlopen(self.via + "/__stats"))

    def cpu(self):
        f = open(f"/proc/{self.p.pid}/stat").read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / TICK

    def peak(self):
        return next(int(l.split()[1]) / 1024 for l in open(f"/proc/{self.p.pid}/status") if l.startswith("VmHWM"))

    def io(self):
        d = dict(l.split(": ") for l in open(f"/proc/{self.p.pid}/io").read().splitlines())
        return int(d["rchar"]), int(d["write_bytes"])

    def stop(self):
        self.p.terminate()
        self.p.wait(120)
        if self.relay:
            self.relay.kill()
            self.relay.wait()


def cli(z, *args, ok=True):
    t = time.monotonic()
    with tempfile.TemporaryFile("w+") as out, tempfile.TemporaryFile("w+") as err:
        p = subprocess.Popen([z, *args], env=ENV, stdout=out, stderr=err)
        _, status, use = os.wait4(p.pid, 0)
        p.returncode = os.waitstatus_to_exitcode(status)
        wall = time.monotonic() - t
        out.seek(0), err.seek(0)
        out, err = out.read(), err.read()
    if p.returncode and ok:
        raise RuntimeError(f"{args}: {err}")
    return out, dict(wall=round(wall, 3), cpu=round(use.ru_utime + use.ru_stime, 2), code=p.returncode, err=err)


def total(*stats):
    """requests and body bytes by kind of path: chunks, or anything else (metadata)"""
    out = dict(requests=0, meta=0, chunks=0)
    for st in stats:
        for path, c in st.items():
            out["requests"] += c["Requests"]
            out["chunks" if "chunks" in path else "meta"] += c["Up"] + c["Down"]
    return out


def size(d):
    return sum(os.lstat(os.path.join(p, f)).st_blocks * 512 for p, _, fs in os.walk(d) for f in fs)


def s3(server, method, path, body=b"", query=None):
    """one signed request"""
    enc = lambda x: urllib.parse.quote(str(x), safe="")
    q = "&".join(f"{enc(k)}={enc(v)}" for k, v in sorted((query or {}).items()))
    now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    sha = hashlib.sha256(body).hexdigest()
    head = {"host": f"127.0.0.1:{server.port}", "x-amz-content-sha256": sha, "x-amz-date": now}
    names, scope = ";".join(sorted(head)), f"{now[:8]}/us-east-1/s3/aws4_request"
    canon = "\n".join([method, urllib.parse.quote(path), q, "".join(f"{k}:{head[k]}\n" for k in sorted(head)), names, sha])
    k = b"AWS4zeros3exampleSecretKeyForM1TestingOnly01"
    for p in scope.split("/"):
        k = hmac.new(k, p.encode(), hashlib.sha256).digest()
    sig = hmac.new(k, f"AWS4-HMAC-SHA256\n{now}\n{scope}\n{hashlib.sha256(canon.encode()).hexdigest()}".encode(), hashlib.sha256).hexdigest()
    head["authorization"] = f"AWS4-HMAC-SHA256 Credential=AKIAZEROS3EXAMPLE01/{scope}, SignedHeaders={names}, Signature={sig}"
    c = http.client.HTTPConnection(head["host"], timeout=120)
    c.request(method, urllib.parse.quote(path) + ("?" + q if q else ""), body, head)
    r = c.getresponse()
    data = r.read()
    if r.status >= 300:
        raise RuntimeError(f"{method} {path}: {r.status} {data[:300]!r}")
    return data
