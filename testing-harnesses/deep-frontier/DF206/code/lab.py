#!/usr/bin/env python3
"""lab.py ZEROS3 WORK OLD.whl NEW.whl [ROUNDS]: arms of HOLDOUT.md over one pair of releases. One JSON line per run on stdout."""
import json, os, re, shutil, signal, subprocess, sys, threading, time, zipfile, hashlib, statistics, http.client, urllib.parse
import boto3
from botocore.config import Config

BIN, WORK, OLD, NEW = sys.argv[1:5]
ROUNDS = int(sys.argv[5]) if len(sys.argv) > 5 else 3
KEYS = ["-access-key", "lab", "-secret-key", "labsecret"]
PORT = 19206
EP = f"http://127.0.0.1:{PORT}"


def tree(whl, to):
    zipfile.ZipFile(whl).extractall(to)
    out = {}
    for d, _, names in os.walk(to):
        for n in names:
            p = os.path.join(d, n)
            out[os.path.relpath(p, to)] = hashlib.md5(open(p, "rb").read()).hexdigest()
    return out


class Server:
    def __init__(self, store):
        self.p = subprocess.Popen([BIN, "serve", "-store", store, "-addr", f"127.0.0.1:{PORT}", *KEYS, *EXTRA], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        for _ in range(500):
            try:
                c = http.client.HTTPConnection("127.0.0.1", PORT, timeout=1)
                c.request("GET", "/")
                c.getresponse().read()
                return
            except OSError:
                time.sleep(0.01)
        raise SystemExit("no server")

    def io(self):
        return {k: int(v) for k, v in (l.split(": ") for l in open(f"/proc/{self.p.pid}/io").read().splitlines())}

    def cpu(self):
        f = open(f"/proc/{self.p.pid}/stat").read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) * 10

    def stop(self, sig=signal.SIGTERM):
        self.p.send_signal(sig)
        self.p.wait()


def z(*a, ok=True):
    r = subprocess.run([BIN, *a], capture_output=True, text=True)
    if ok and r.returncode:
        raise SystemExit(f"{a}: {r.stdout[-800:]} {r.stderr[-800:]}")
    return r


def remote(cmd, *a, sub=None, ok=True):
    return z(*cmd, "-endpoint", EP, *KEYS, *a, ok=ok)


def s3():
    return boto3.client("s3", endpoint_url=EP, aws_access_key_id="lab", aws_secret_access_key="labsecret", region_name="us-east-1", config=Config(retries={"max_attempts": 1}))


def listing(c, prefix):
    out, tok = {}, {}
    while True:
        r = c.list_objects_v2(Bucket="app", Prefix=prefix, **tok)
        out.update({o["Key"][len(prefix):]: o["ETag"].strip('"') for o in r.get("Contents", [])})
        if not r.get("IsTruncated"):
            return out
        tok = {"ContinuationToken": r["NextContinuationToken"]}


class Poller(threading.Thread):
    """Looks at names that differ between the releases, in one listing request each: old, new or mixed."""

    def __init__(self, old, new):
        super().__init__(daemon=True)
        self.c, self.go, self.looks, self.mixed, self.old, self.new = s3(), True, 0, 0, old, new

    def run(self):
        while self.go:
            try:
                r = self.c.list_objects_v2(Bucket="app", Prefix="site/", MaxKeys=1000)
            except Exception:
                continue
            got = {o["Key"][5:]: o["ETag"].strip('"') for o in r.get("Contents", [])}
            last = max(got) if got and r.get("IsTruncated") else None
            same = lambda w: got == {k: v for k, v in w.items() if last is None or k <= last}
            self.looks += 1
            self.mixed += not (same(self.old) or same(self.new))
            time.sleep(0.002)


def du(store):
    return sum(os.lstat(os.path.join(d, f)).st_blocks * 512 for d, _, l in os.walk(store) for f in l)


def deletes(old, new):
    gone, c = [k for k in old if k not in new], s3()
    for i in range(0, len(gone), 1000):
        c.delete_objects(Bucket="app", Delete={"Objects": [{"Key": "site/" + k} for k in gone[i:i + 1000]], "Quiet": True})


def bytes_of(text):
    m = re.search(r"([\d.]+) (B|KiB|MiB|GiB)", text)
    return int(float(m[1]) * {"B": 1, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30}[m[2]])


def uploaded(r):
    m = re.search(r"Uploaded[^:]*: *(.*)", r.stdout)
    return bytes_of(m[1]) if m else None


def run(arm, src, new_dir, old, new, archive, snap, kill=False):
    store = os.path.join(WORK, "run")
    shutil.rmtree(store, ignore_errors=True)
    shutil.copytree(src, store)
    s = Server(store)
    io0, cpu0 = s.io(), s.cpu()
    p = Poller(old, new)
    p.start()
    out = {"arm": arm}
    t0 = time.perf_counter()
    t = lambda: round((time.perf_counter() - t0) * 1000, 1)
    if arm == "place":
        out["sent"] = uploaded(remote(["sync"], new_dir, "s3://app/site"))
        deletes(old, new)
        out["ready"] = out["decided"] = t()
        out["decision"] = out["ready"]
    elif arm == "hand":
        out["sent"] = uploaded(remote(["sync"], new_dir, "s3://app/next"))
        out["ready"] = t()
        remote(["rename"], "-replace", "s3://app/next/", "s3://app/site/")
    elif arm == "archive":
        r = json.loads(remote(["archive", "import"], archive).stdout)
        out["sent"] = r["bytes_sent"]
        remote(["snapshot", "restore"], snap, "s3://app/next")
        out["ready"] = t()
        remote(["rename"], "-replace", "s3://app/next/", "s3://app/site/")
    else:
        sid = remote(["stage", "create"], "s3://app/site").stdout.strip()
        if arm == "stage":
            r = json.loads(remote(["stage", "put"], "-mirror", sid, new_dir, "s3://app/site").stdout)
            out["sent"], out["put"] = r["uploaded"], {k: r[k] for k in ("files_sent", "kept", "deletions")}
        else:
            r = json.loads(remote(["stage", "import"], "-mirror", sid, "s3://app/site", archive).stdout)
            out["sent"] = r["bytes_sent"]
        out["ready"] = t()
        c = json.loads(remote(["stage", "check"], sid).stdout)
        assert c["ready"], c
        out["checked"], out["verified"] = t(), c["verified_bytes"]
        out["staged_disk"] = du(store)
        a = t()
        remote(["stage", "commit"], "-prepared", c["prepared"], sid)
    if "decision" not in out:
        out["total"] = t()
        out["decision"] = round(out["total"] - (a if arm.startswith("stage") else out["ready"]), 1)
    time.sleep(0.1)
    p.go = False
    p.join()
    io1 = s.io()
    out.update(looks=p.looks, mixed=p.mixed, cpu=s.cpu() - cpu0, written=io1["write_bytes"] - io0["write_bytes"], read=io1["rchar"] - io0["rchar"])
    c = s3()
    if listing(c, "site/") != new:
        raise SystemExit(arm + ": not the new release")
    if arm == "archive":
        remote(["snapshot", "delete"], snap)
    if arm.startswith("stage"):
        remote(["stage", "discard"], sid)
    s.stop()
    for cmd in (["gc", "-apply"], ["repack", "-apply"], ["gc", "-apply"]):
        z(cmd[0], "-store", store, *cmd[1:])
    out["settled"] = du(store)
    return out


def killed(src, new_dir, old, new):
    """SIGKILL of the server half way through a staged put, then the same command."""
    store = os.path.join(WORK, "run")
    shutil.rmtree(store, ignore_errors=True)
    shutil.copytree(src, store)
    s = Server(store)
    sid = remote(["stage", "create"], "s3://app/site").stdout.strip()
    p = subprocess.Popen([BIN, "stage", "put", "-endpoint", EP, *KEYS, "-mirror", sid, new_dir, "s3://app/site"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    while p.poll() is None:
        try:
            if json.loads(remote(["stage", "show"], sid).stdout)["objects"] >= CUT:
                break
        except SystemExit:
            break
    s.stop(signal.SIGKILL)
    p.kill()  # a client that waits for the server to come back would go on by itself
    p.wait()
    s = Server(store)
    if listing(s3(), "site/") != old:
        raise SystemExit("the live names changed")
    had = json.loads(remote(["stage", "show"], sid).stdout)["objects"]
    r = json.loads(remote(["stage", "put"], "-mirror", sid, new_dir, "s3://app/site").stdout)
    remote(["stage", "commit"], sid)
    if listing(s3(), "site/") != new:
        raise SystemExit("not the new release")
    s.stop()
    return {"arm": "killed", "had": had, "resumed": r["resumed"], "sent": r["uploaded"]}


EXTRA = []
shutil.rmtree(WORK, ignore_errors=True)
os.makedirs(WORK)
old, new = tree(OLD, WORK + "/old"), tree(NEW, WORK + "/new")
CUT = max(1, sum(old.get(k) != v for k, v in new.items()) // 3)
base, other = WORK + "/base", WORK + "/other"
for store, d, name in ((base, "old", "app"), (other, "new", "rel")):
    s = Server(store)
    s3().create_bucket(Bucket=name)
    remote(["sync"], f"{WORK}/{d}", f"s3://{name}/site")
    if name == "rel":
        out = remote(["snapshot", "create"], "-json", "s3://rel/site").stdout
        snap = json.loads(out)["snapshot_id"]
    s.stop()
z("archive", "create", "-store", other, "-out", WORK + "/new.tar", "-snapshot", snap)
info = {"old": os.path.basename(OLD), "new": os.path.basename(NEW), "files": len(new), "changed": sum(old.get(k) != v for k, v in new.items()),
        "gone": sum(k not in new for k in old), "bytes": sum(os.path.getsize(f"{WORK}/new/{k}") for k in new), "archive": os.path.getsize(WORK + "/new.tar")}
print(json.dumps(info), flush=True)
arms = ["place", "hand", "stage", "archive", "stage-archive"]
for r in range(ROUNDS):
    for arm in arms[r % 5:] + arms[:r % 5]:
        x = run(arm, base, WORK + "/new", old, new, WORK + "/new.tar", snap)
        print(json.dumps({"round": r, **x}), flush=True)
print(json.dumps(killed(base, WORK + "/new", old, new)), flush=True)
