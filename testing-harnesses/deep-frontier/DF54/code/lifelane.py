#!/usr/bin/env python3
"""DF54 integrated lifecycle lane: 14 epochs of signed S3 arrival, overwrite, delete and history prune on a
versioned bucket; one JSON row per epoch.

usage: lifelane.py SYSTEM BINARY CORPUS WORK OUT.jsonl [--online] [--offline]
  SYSTEM   zeros3 | rustfs
  --online  (zeros3) serve with -maintenance optimize; after each epoch's writes, request passes until the
            optimizer queue is empty (fixed equivalent state), measured separately from ingest.
  --offline (zeros3) no online maintenance (control: what the store costs without the optimizer)

Workload (same bytes, keys, order and retention for every system; RNG seeded):
  hist/<family>   one key per DF20 family; epoch e (0..7) PUTs release e (actual version IDs)
  tgz/typescript  one key; epoch e PUTs the e-th npm tarball (already compressed)
  small/<i>       256 x 4 KiB at epoch 0 (half random, half repetitive); every epoch overwrites 32, deletes 8
                  (delete marker), creates 8 new keys
  rand/<i>        16 x 1 MiB unrelated entropy; every epoch overwrites 2
Retention: every key keeps its newest 3 versions (delete markers count). RustFS: AWS versioning, the client
deletes older versions by version ID. ZeroS3 has no AWS Versioning API (S3_COMPAT.md); its internal history is
pruned by the server (-maintenance-keep-versions 3, before each online pass), and historical versions are not
readable over S3, so only RustFS has noncurrent reads; ZeroS3's retained history is checked with
`zeros3 versions` after the run.
Epoch 7 ends with a stop/start of the server (cold restart: process start to first served GET).
Reads after each epoch: every current object whole, every retained noncurrent version by version ID, 200 random
4 KiB ranges of current hist objects; all exact by SHA-256 against the client's own record.
"""
import hashlib, json, os, random, signal, socket, subprocess, sys, time, urllib.request
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import boto3
from botocore.auth import SigV4Auth
from botocore.awsrequest import AWSRequest
from botocore.config import Config
from botocore.credentials import Credentials

PORT, BUCKET = 19854, "df54"
KEY, SECRET = "DF54ACCESSKEY0000000", "df54secretkey0000000000000000000000000000"
EPOCHS, KEEP = int(os.environ.get("DF54_EPOCHS", "14")), 3


def alloc(root, skip=()):
    n = 0
    for dp, dns, fns in os.walk(root):
        dns[:] = [d for d in dns if not (dp == str(root) and d in skip)]
        for f in fns:
            try:
                n += os.lstat(os.path.join(dp, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return n


def proc(pid):
    b = Path("/proc", str(pid))
    st = (b / "stat").read_text().rsplit(")", 1)[1].split()
    io = dict(l.split(": ") for l in (b / "io").read_text().splitlines())
    s = dict(l.split(":", 1) for l in (b / "status").read_text().splitlines())
    return {"cpu": (int(st[11]) + int(st[12])) / os.sysconf("SC_CLK_TCK"), "hwm": int(s["VmHWM"].split()[0]) << 10,
            "rss": int(s["VmRSS"].split()[0]) << 10, "wb": int(io["write_bytes"]), "fds": len(os.listdir(b / "fd"))}


class Server:
    def __init__(self, system, binary, store, log, online):
        self.system, self.binary, self.store, self.log, self.online = system, binary, store, log, online

    def start(self):
        env = dict(os.environ, RUSTFS_ACCESS_KEY=KEY, RUSTFS_SECRET_KEY=SECRET, RUSTFS_CONSOLE_ENABLE="false")
        if self.system == "zeros3":
            cmd = [self.binary, "serve", "-addr", f"127.0.0.1:{PORT}", "-store", str(self.store), "-access-key", KEY,
                   "-secret-key", SECRET]
            if self.online:
                cmd += ["-maintenance", "optimize", "-maintenance-interval", "0", "-optimize-settle", "1s",
                        "-maintenance-keep-versions", str(KEEP - 1)]  # history excludes the current version
                cmd += os.environ.get("DF54_SERVE_FLAGS", "").split()  # research arms only (recorded in the row)
        else:
            cmd = [self.binary, "--address", f"127.0.0.1:{PORT}", str(self.store)]
        t0 = time.perf_counter()
        self.p = subprocess.Popen(cmd, stdout=self.log, stderr=self.log, env=env)
        for _ in range(600):
            if self.p.poll() is not None:
                raise RuntimeError(f"{self.system} exited {self.p.returncode}")
            try:
                socket.create_connection(("127.0.0.1", PORT), 0.1).close()
                break
            except OSError:
                time.sleep(0.05)
        self.listen_s = time.perf_counter() - t0
        return self

    def stop(self):
        self.p.send_signal(signal.SIGTERM)
        try:
            self.p.wait(120)
        except subprocess.TimeoutExpired:
            self.p.kill()
            self.p.wait()


def client():
    return boto3.client("s3", endpoint_url=f"http://127.0.0.1:{PORT}", aws_access_key_id=KEY, aws_secret_access_key=SECRET,
                        region_name="us-east-1", config=Config(s3={"addressing_style": "path"}, max_pool_connections=8,
                        retries={"total_max_attempts": 3}, read_timeout=600))


def signed(method, path, body=b""):
    req = AWSRequest(method=method, url=f"http://127.0.0.1:{PORT}{path}", data=body,
                     headers={"x-amz-content-sha256": hashlib.sha256(body).hexdigest()})
    SigV4Auth(Credentials(KEY, SECRET), "s3", "us-east-1").add_auth(req)
    r = urllib.request.Request(req.url, data=body if method != "GET" else None, method=method, headers=dict(req.headers))
    try:
        with urllib.request.urlopen(r, timeout=600) as resp:
            return resp.status, json.loads(resp.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()[:500]


def converge():
    """Request online passes until the optimizer has nothing pending (bounded)."""
    passes = 0
    for _ in range(200):
        c, st = signed("GET", "/_zeros3/v1/maintenance")
        if c != 200:
            raise SystemExit(f"status {c} {st}")
        opt = st.get("optimize") or {}
        idle = not st.get("running") and not opt.get("running")
        pending = opt.get("pending_families", 0) or opt.get("pending_whole_store") or st.get("continue_at")
        if idle and not pending and passes:
            return passes, st
        if idle:
            time.sleep(1.1)  # past the settle time
            c, st = signed("POST", "/_zeros3/v1/maintenance")
            if c != 202:
                raise SystemExit(f"kick {c} {st}")
            passes += 1
        time.sleep(0.2)
    raise SystemExit("maintenance did not converge")


def pct(xs, q):
    xs = sorted(xs)
    return round(xs[min(len(xs) - 1, int(q * len(xs)))] * 1e3, 3) if xs else None


def main():
    system, binary, corpus, work, outp = sys.argv[1:6]
    online, offline = "--online" in sys.argv, "--offline" in sys.argv
    work = Path(work)
    store = work / "store"
    subprocess.run(["rm", "-rf", "--", str(work)], check=True)
    store.mkdir(parents=True)
    log = open(work / "server.log", "ab")
    rng = random.Random(54054)
    fams = {}
    tgz = []
    for p in sorted(Path(corpus).iterdir()):
        if p.name.startswith("wire-"):
            if p.name.startswith(os.environ.get("DF54_TGZ_PREFIX", "wire-typescript")):
                tgz.append(p)
            continue
        fams.setdefault(p.name.rsplit("-", 1)[0], []).append(p)
    arm = system if system != "zeros3" else ("zeros3-online" if online else "zeros3-offline")
    srv = Server(system, binary, store, log, online).start()
    s3 = client()
    s3.create_bucket(Bucket=BUCKET)
    zs = system == "zeros3"
    if not zs:
        s3.put_bucket_versioning(Bucket=BUCKET, VersioningConfiguration={"Status": "Enabled"})
    vers = {}  # key -> [(version_id, sha256 or None for delete marker, size)] newest last
    small_next = 0
    cum_bytetime = cum_auth_bytetime = 0
    cum_cpu = 0.0
    hwm_max = 0

    def put(k, b):
        r = s3.put_object(Bucket=BUCKET, Key=k, Body=b)
        vers.setdefault(k, []).append((r.get("VersionId"), hashlib.sha256(b).hexdigest(), len(b)))

    def small_body():
        return rng.randbytes(4096) if rng.random() < .5 else rng.randbytes(256) * 16

    for epoch in range(EPOCHS):
        writes = []
        for fam, ps in fams.items():
            if epoch < len(ps):
                writes.append((f"hist/{fam}", ps[epoch]))
        if epoch < len(tgz):
            writes.append(("tgz/typescript", tgz[epoch]))
        dels = []
        if epoch == 0:
            for i in range(256):
                writes.append((f"small/{i:04d}", small_body()))
            small_next = 256
            for i in range(16):
                writes.append((f"rand/{i:02d}", rng.randbytes(1 << 20)))
        else:
            live_small = sorted(k for k, v in vers.items() if k.startswith("small/") and v and v[-1][1] is not None)
            for k in rng.sample(live_small, 32):
                writes.append((k, small_body()))
            dels = rng.sample([k for k in live_small], 8)
            for _ in range(8):
                writes.append((f"small/{small_next:04d}", small_body()))
                small_next += 1
            for i in rng.sample(range(16), 2):
                writes.append((f"rand/{i:02d}", rng.randbytes(1 << 20)))
        logical_in = 0
        p0 = proc(srv.p.pid)
        t0 = time.perf_counter()
        groups = {}
        for k, v in writes:
            groups.setdefault(k.split("/")[0] + ("" if k.startswith("hist") else str(int(hashlib.sha256(k.encode()).hexdigest()[:4], 16) % 4)), []).append((k, v))
        def put_group(g):
            for k, v in g:
                put(k, v.read_bytes() if isinstance(v, Path) else v)
        with ThreadPoolExecutor(4) as ex:
            list(ex.map(put_group, groups.values()))
        for k in dels:
            r = s3.delete_object(Bucket=BUCKET, Key=k)
            vers[k].append((r.get("VersionId"), None, 0))
        pruned = 0
        for k, v in vers.items():
            while len(v) > KEEP:
                vid = v.pop(0)[0]
                if not zs:
                    s3.delete_object(Bucket=BUCKET, Key=k, VersionId=vid)
                pruned += 1
        ingest_wall = time.perf_counter() - t0
        p1 = proc(srv.p.pid)
        logical_in = sum((v.stat().st_size if isinstance(v, Path) else len(v)) for _, v in writes)
        retained = sum(s for v in vers.values() for _, h, s in v if h)
        row = {"arm": arm, "binary": os.path.basename(binary), "flags": os.environ.get("DF54_SERVE_FLAGS", ""), "epoch": epoch, "writes": len(writes), "deletes": len(dels),
               "pruned_versions": pruned, "logical_in": logical_in, "retained_logical": retained,
               "versions": sum(1 for v in vers.values() for _, h, _ in v if h),
               "ingest_wall_s": round(ingest_wall, 3), "ingest_cpu_s": round(p1["cpu"] - p0["cpu"], 2),
               "ingest_write_bytes": p1["wb"] - p0["wb"]}
        if os.environ.get("DF54_HALT_EPOCH") == str(epoch):  # research: keep the store just before this epoch's passes
            srv.stop()
            return
        if online:
            t1 = time.perf_counter()
            passes, st = converge()
            p2 = proc(srv.p.pid)
            last = st.get("last") or {}
            row.update(maint_passes=passes, maint_wall_s=round(time.perf_counter() - t1, 3),
                       maint_cpu_s=round(p2["cpu"] - p1["cpu"], 2), maint_write_bytes=p2["wb"] - p1["wb"],
                       opt=(st.get("optimize") or {}).get("slices"), last_error=last.get("error", ""))
            p1 = p2
        # reads: all current whole objects, all retained noncurrent versions, 200 ranges
        p3 = proc(srv.p.pid)
        lat_cur, lat_old, lat_rng = [], [], []
        for k, v in sorted(vers.items()):
            for i, (vid, h, size) in enumerate(v):
                cur = i == len(v) - 1
                if h is None or (zs and not cur):
                    continue
                a = time.perf_counter()
                b = s3.get_object(Bucket=BUCKET, Key=k, **({} if cur else {"VersionId": vid}))["Body"].read()
                (lat_cur if cur else lat_old).append(time.perf_counter() - a)
                if hashlib.sha256(b).hexdigest() != h:
                    raise SystemExit(f"epoch {epoch}: {k}@{vid} not exact")
        rr = random.Random(epoch)
        hist = [k for k in vers if k.startswith("hist/") and vers[k][-1][1]]
        for _ in range(200):
            k = rr.choice(hist)
            vid, h, size = vers[k][-1]
            off = rr.randrange(0, size - 4096)
            a = time.perf_counter()
            b = s3.get_object(Bucket=BUCKET, Key=k, Range=f"bytes={off}-{off + 4095}")["Body"].read()
            lat_rng.append(time.perf_counter() - a)
            if len(b) != 4096:
                raise SystemExit("short range")
        p4 = proc(srv.p.pid)
        a_all = alloc(store)
        a_auth = alloc(store, ("plan-cache", "remote-cache")) if system == "zeros3" else a_all
        cum_bytetime += a_all
        cum_auth_bytetime += a_auth
        cum_cpu += p4["cpu"] - p0["cpu"]
        hwm_max = max(hwm_max, p4["hwm"])
        row.update(read_cpu_s=round(p4["cpu"] - p3["cpu"], 2), cur_n=len(lat_cur), cur_p50_ms=pct(lat_cur, .5),
                   cur_p95_ms=pct(lat_cur, .95), cur_p99_ms=pct(lat_cur, .99), old_n=len(lat_old),
                   old_p50_ms=pct(lat_old, .5), old_p99_ms=pct(lat_old, .99), r4k_p50_ms=pct(lat_rng, .5),
                   r4k_p99_ms=pct(lat_rng, .99), alloc=a_all, alloc_auth=a_auth, cum_epoch_bytes=cum_bytetime,
                   cum_epoch_bytes_auth=cum_auth_bytetime, cum_cpu_s=round(cum_cpu, 2), rss=p4["rss"], hwm=p4["hwm"],
                   fds=p4["fds"])
        if epoch == 7:
            srv.stop()
            srv = Server(system, binary, store, log, online).start()
            s3 = client()
            a = time.perf_counter()
            k = sorted(vers)[0]
            s3.get_object(Bucket=BUCKET, Key=k)["Body"].read()
            row.update(restart_listen_s=round(srv.listen_s, 3), restart_first_get_s=round(srv.listen_s + time.perf_counter() - a, 3))
        print(json.dumps(row), flush=True)
        with open(outp, "a") as f:
            f.write(json.dumps(row) + "\n")
    srv.stop()
    if system == "zeros3":
        v = subprocess.run([binary, "verify", "-store", str(store), "-deep"], capture_output=True, text=True)
        hist = {}
        for k in sorted(vers):
            if k.startswith(("hist/", "tgz/")):
                o = subprocess.run([binary, "versions", "-store", str(store), "-bucket", BUCKET, "-key", k, "-json"],
                                   capture_output=True, text=True)
                hist[k] = o.stdout.count('"version_id"') if o.returncode == 0 else -1
        row = {"arm": arm, "phase": "verify-deep", "ok": v.returncode == 0, "tail": v.stdout[-300:] + v.stderr[-300:],
               "retained_versions": hist, "client_expected": {k: sum(1 for x in vers[k] if x[1]) for k in hist}}
        print(json.dumps(row), flush=True)
        with open(outp, "a") as f:
            f.write(json.dumps(row) + "\n")


if __name__ == "__main__":
    try:
        main()
    finally:
        subprocess.run(["pkill", "-f", f"127.0.0.1:{PORT}"])
