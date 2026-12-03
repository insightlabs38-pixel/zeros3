#!/usr/bin/env python3
"""DF28 signed-S3 system lane: one engine, one fresh store, one workload; one JSON row per phase.

usage: s3lane.py SYSTEM BINARY CORPUS WORK OUT.jsonl [--maint]
  SYSTEM  zeros3 | rustfs
  --maint (zeros3) after ingest and reads: stop, run offline optimize + reclaim, restart, read again.

Workload (identical bytes for every system, each version under its own key, so retained history is equal):
  hist/<family>/<object>   the 40 DF20 history objects (5 families x 8 releases, authentic)
  tgz/<object>             8 already-compressed npm tarballs (wire-typescript-*)
  rand/<i>                 16 x 1 MiB unrelated entropy (seeded)
  small/<i>                256 x 4 KiB, half random, half a repeated 256-byte block (seeded)
Reads: every object whole once (exact SHA-256), then N random 4 KiB and 64 KiB ranges (exact), HEAD.
Allocation is st_blocks*512 over the whole store directory; for zeros3 also without plan-cache/ and remote-cache/.
"""
import hashlib, json, os, random, signal, socket, subprocess, sys, time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import boto3
from botocore.config import Config

PORT, BUCKET = 19828, "df28"
KEY, SECRET = "DF28ACCESSKEY0000000", "df28secretkey0000000000000000000000000000"
RANGES = int(os.environ.get("DF28_RANGES", "300"))


def workload(corpus):
    rng = random.Random(28028)
    fams = {}
    for p in sorted(Path(corpus).iterdir()):
        if p.name.startswith("wire-"):
            if p.name.startswith("wire-typescript"):
                yield f"tgz/{p.name}", p
            continue
        fam = p.name.rsplit("-", 1)[0]
        fams.setdefault(fam, []).append(p)
    for fam, ps in fams.items():
        for p in ps:  # name order is release order for these families
            yield f"hist/{fam}/{p.name}", p
    for i in range(16):
        yield f"rand/{i:02d}", rng.randbytes(1 << 20)
    for i in range(256):
        yield f"small/{i:03d}", rng.randbytes(4096) if i % 2 else rng.randbytes(256) * 16


def body(v):
    return v.read_bytes() if isinstance(v, Path) else v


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


def proc_sample(pid):
    base = Path("/proc", str(pid))
    st = (base / "stat").read_text().rsplit(")", 1)[1].split()
    io = dict(l.split(": ") for l in (base / "io").read_text().splitlines())
    status = dict(l.split(":", 1) for l in (base / "status").read_text().splitlines())
    return {"cpu": (int(st[11]) + int(st[12])) / os.sysconf("SC_CLK_TCK"), "hwm": int(status["VmHWM"].split()[0]) << 10,
            "wb": int(io["write_bytes"])}


class Server:
    def __init__(self, system, binary, store, log):
        self.system, self.binary, self.store, self.log = system, binary, store, log

    def __enter__(self):
        env = dict(os.environ, RUSTFS_ACCESS_KEY=KEY, RUSTFS_SECRET_KEY=SECRET, RUSTFS_CONSOLE_ENABLE="false")
        if self.system == "zeros3":
            cmd = [self.binary, "serve", "-addr", f"127.0.0.1:{PORT}", "-store", str(self.store), "-access-key", KEY, "-secret-key", SECRET]
        else:
            cmd = [self.binary, "--address", f"127.0.0.1:{PORT}", str(self.store)]
        self.p = subprocess.Popen(cmd, stdout=self.log, stderr=self.log, env=env)
        for _ in range(300):
            if self.p.poll() is not None:
                raise RuntimeError(f"{self.system} exited {self.p.returncode}")
            try:
                socket.create_connection(("127.0.0.1", PORT), 0.1).close()
                break
            except OSError:
                time.sleep(0.1)
        time.sleep(0.5)
        return self

    def __exit__(self, *a):
        self.p.send_signal(signal.SIGTERM)
        try:
            self.p.wait(60)
        except subprocess.TimeoutExpired:
            self.p.kill()
            self.p.wait()


def client(n=8):
    return boto3.client("s3", endpoint_url=f"http://127.0.0.1:{PORT}", aws_access_key_id=KEY, aws_secret_access_key=SECRET,
                        region_name="us-east-1", config=Config(s3={"addressing_style": "path"}, max_pool_connections=n,
                        request_checksum_calculation="when_required", response_checksum_validation="when_required",
                        retries={"total_max_attempts": 1}, read_timeout=120))


def pct(xs, q):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(q * len(xs)))] if xs else None


def reads(s3, sums, sizes, phase, rng):
    keys = sorted(sums)
    t0, lat = time.perf_counter(), []
    for k in keys:
        a = time.perf_counter()
        b = s3.get_object(Bucket=BUCKET, Key=k)["Body"].read()
        lat.append(time.perf_counter() - a)
        if hashlib.sha256(b).hexdigest() != sums[k]:
            raise SystemExit(f"{phase}: {k} not exact")
    whole = {"whole_s": time.perf_counter() - t0, "whole_p50_ms": pct(lat, .5) * 1e3, "whole_p99_ms": pct(lat, .99) * 1e3}
    out = {**whole}
    big = [k for k in keys if sizes[k] >= 1 << 20]
    for n in (4096, 65536):
        lat = []
        for _ in range(RANGES):
            k = rng.choice(big)
            off = rng.randrange(0, sizes[k] - n)
            a = time.perf_counter()
            b = s3.get_object(Bucket=BUCKET, Key=k, Range=f"bytes={off}-{off + n - 1}")["Body"].read()
            lat.append(time.perf_counter() - a)
            if len(b) != n or hashlib.sha256(b).hexdigest() != hashlib.sha256(RANGE_SRC[k][off:off + n]).hexdigest():
                raise SystemExit(f"{phase}: range {k}@{off} not exact")
        out[f"r{n // 1024}k_p50_ms"], out[f"r{n // 1024}k_p95_ms"], out[f"r{n // 1024}k_p99_ms"] = (pct(lat, q) * 1e3 for q in (.5, .95, .99))
    lat = []
    for k in keys[:200]:
        a = time.perf_counter()
        s3.head_object(Bucket=BUCKET, Key=k)
        lat.append(time.perf_counter() - a)
    out["head_p50_ms"] = pct(lat, .5) * 1e3
    return out


RANGE_SRC = {}


def main():
    system, binary, corpus, work, outp = sys.argv[1:6]
    maint = "--maint" in sys.argv
    work = Path(work)
    store = work / "store"
    subprocess.run(["rm", "-rf", str(work)], check=True)
    store.mkdir(parents=True)
    log = open(work / "server.log", "ab")
    items = list(workload(corpus))
    sums, sizes = {}, {}
    for k, v in items:
        b = body(v)
        sums[k], sizes[k] = hashlib.sha256(b).hexdigest(), len(b)
        if len(b) >= 1 << 20:
            RANGE_SRC[k] = b
    logical = sum(sizes.values())
    rows = []

    def emit(phase, **kw):
        r = {"system": system, "binary": os.path.basename(binary), "phase": phase, "logical": logical, "objects": len(items), **kw}
        rows.append(r)
        print(json.dumps(r), flush=True)
        with open(outp, "a") as f:
            f.write(json.dumps(r) + "\n")

    def zalloc():
        return {"alloc": alloc(store), "alloc_auth": alloc(store, ("plan-cache", "remote-cache"))} if system == "zeros3" else {"alloc": alloc(store)}

    with Server(system, binary, store, log) as srv:
        s3 = client(4)
        s3.create_bucket(Bucket=BUCKET)
        s0 = proc_sample(srv.p.pid)
        t0 = time.perf_counter()
        # sequential within a family (release order), 4 families/streams in parallel
        groups = {}
        for k, v in items:
            groups.setdefault(k.rsplit("/", 1)[0], []).append((k, v))

        def put_group(g):
            for k, v in g:
                s3.put_object(Bucket=BUCKET, Key=k, Body=body(v))
        with ThreadPoolExecutor(4) as ex:
            list(ex.map(put_group, groups.values()))
        wall = time.perf_counter() - t0
        s1 = proc_sample(srv.p.pid)
        time.sleep(2)
        emit("ingest", put_s=wall, put_mbps=logical / wall / 1e6, server_cpu_s=s1["cpu"] - s0["cpu"], server_hwm=s1["hwm"],
             server_write_bytes=s1["wb"] - s0["wb"], **zalloc())
        s2 = proc_sample(srv.p.pid)
        r = reads(s3, sums, sizes, "ingest", random.Random(7))
        s3_ = proc_sample(srv.p.pid)
        emit("reads", server_cpu_s=s3_["cpu"] - s2["cpu"], server_hwm=s3_["hwm"], **r)
    if not maint:
        return
    z = [binary]
    steps = [["authority", "optimize", "-store", str(store), "-apply"], ["gc", "-store", str(store), "-apply"],
             ["repack", "-store", str(store), "-apply", "-recompress", "-max-live-percent", "100"],
             ["compact", "-store", str(store), "-apply"], ["gc", "-store", str(store), "-apply"]]
    for st in steps:
        t0, u0 = time.perf_counter(), os.times()
        p = subprocess.run(z + st, capture_output=True, text=True)
        if p.returncode:
            raise SystemExit(f"{st}: {p.stderr[-2000:]}")
        u = os.times()
        emit("maint:" + st[0] + (":" + st[1] if st[0] == "authority" else ""), seconds=time.perf_counter() - t0,
             children_cpu_s=u.children_user + u.children_system - u0.children_user - u0.children_system, **zalloc())
    v = subprocess.run(z + ["verify", "-store", str(store), "-deep"], capture_output=True, text=True)
    emit("verify", ok=v.returncode == 0, **zalloc())
    with Server(system, binary, store, log) as srv:
        s3 = client(4)
        s2 = proc_sample(srv.p.pid)
        r = reads(s3, sums, sizes, "maintained", random.Random(7))
        s3_ = proc_sample(srv.p.pid)
        emit("reads-maintained", server_cpu_s=s3_["cpu"] - s2["cpu"], server_hwm=s3_["hwm"], **r)


if __name__ == "__main__":
    main()
