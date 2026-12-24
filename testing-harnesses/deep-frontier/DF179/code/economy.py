"""usage: economy.py ZEROS3 WORKDIR SET
What it costs to move and restore the captures of one application: documents (every file of a source release as an object),
a disk (an ext4 image of another project's release) and PostgreSQL on a file tree. SET names the releases. State 0 is
moved to an empty store, state 1 (next releases, more transactions) to one that has state 0."""
import collections, glob, hashlib, json, os, random, shutil, signal, subprocess, sys, time, urllib.request, zipfile
from lab import *

SETS = {
    "dev": (("golang.org/x/tools", "v0.51.0", "v0.52.0"), ("golang.org/x/net", "v0.48.0", "v0.49.0")),
    "held": (("k8s.io/client-go", "v0.34.1", "v0.34.2"), ("github.com/prometheus/prometheus", "v0.306.0", "v0.307.0")),
}
z, work, name = sys.argv[1], sys.argv[2], sys.argv[3]
docs, disk = SETS[name]
own(work)
out = open(work + "/results.jsonl", "w")


def say(**k):
    print(json.dumps(k), flush=True)
    out.write(json.dumps(k) + "\n")


def sh(*a, **kw):
    t = time.monotonic()
    r = subprocess.run(a, capture_output=True, text=True, **kw)
    if r.returncode:
        raise RuntimeError(f"{a}: {r.stdout[-500:]} {r.stderr[-1500:]}")
    return r.stdout, time.monotonic() - t


def fetch(mod, v):
    d = f"/var/tmp/df179/src/{mod.replace('/', '_')}@{v}"
    if not os.path.isdir(d):
        os.makedirs(os.path.dirname(d), exist_ok=True)
        esc = "".join("!" + c.lower() if c.isupper() else c for c in mod)
        urllib.request.urlretrieve(f"https://proxy.golang.org/{esc}/@v/{v}.zip", d + ".zip")
        zipfile.ZipFile(d + ".zip").extractall(d + ".tmp")
        os.rename(f"{d}.tmp/{mod}@{v}", d)
    return d


def size(d):
    """allocated bytes below d"""
    return sum(os.lstat(os.path.join(p, f)).st_blocks * 512 for p, _, fs in os.walk(d) for f in fs)


def tree_sums(d):
    res = {}
    for p, ds, fs in os.walk(d):
        for f in fs:
            q = os.path.join(p, f)
            if f not in ("catalog.json", "capture.json"):
                res[os.path.relpath(q, d)] = os.readlink(q) if os.path.islink(q) else hashlib.file_digest(open(q, "rb"), "sha256").hexdigest()
    return res


class Peak:
    """the largest allocated size of paths while running, polled"""

    def __init__(self, *paths):
        import threading
        self.paths, self.top, self.go = paths, 0, True
        self.t = threading.Thread(target=self.loop)
        self.t.start()

    def loop(self):
        while self.go:
            try:
                self.top = max(self.top, sum(size(p) if os.path.isdir(p) else os.path.getsize(p) for q in self.paths for p in glob.glob(q)))
            except FileNotFoundError:
                pass
            time.sleep(0.05)

    def end(self):
        self.go = False
        self.t.join()
        return self.top


image = [work + "/disk0.img", work + "/disk1.img"]
sh("truncate", "-s", "512M", image[0])
sh("mkfs.ext4", "-q", "-O", "^has_journal", "-E", "lazy_itable_init=0,hash_seed=7f7f7f7f-7f7f-4f7f-8f7f-7f7f7f7f7f7f", "-U", "7f7f7f7f-7f7f-4f7f-8f7f-7f7f7f7f7f7f", "-d", fetch(*disk[:2]), image[0])
sh("cp", "--sparse=always", image[0], image[1])
new = fetch(disk[0], disk[2])  # changed files are written into the same file system
cmds, olds = [], fetch(*disk[:2])
for p, ds, fs in os.walk(new):
    rel = os.path.relpath(p, new)
    for d in ds:
        if not os.path.isdir(f"{olds}/{rel}/{d}"):
            cmds.append(f'mkdir "/{os.path.normpath(rel + "/" + d)}"')
    for f in fs:
        r = os.path.normpath(rel + "/" + f)
        o = f"{olds}/{r}"
        if not os.path.exists(o):
            cmds.append(f'write "{new}/{r}" "/{r}"')
        elif open(o, "rb").read() != open(f"{new}/{r}", "rb").read():
            cmds += [f'rm "/{r}"', f'write "{new}/{r}" "/{r}"']
sh("debugfs", "-w", "-f", "/dev/stdin", image[1], input="\n".join(cmds) + "\n")

store, mnt, sock = work + "/a", own(work + "/mnt"), own(work + "/sock")
tree = json.loads(offline(z, "tree", "create", "-store", store))["tree"]
os.chmod(image[0], 0o644)
vol = json.loads(offline(z, "volume", "import", "-store", store, image[0]))["volume"]
A = Server(z, store, 9179, [(mnt, "tree:" + tree)])
B = Server(z, own(work + "/bs") + "/b", 9180)
C = Server(z, own(work + "/cs") + "/c", 9181)
s3 = A.client()
s3.call("PUT", "/app")
data = mnt + "/pg"
pg_init(data)
pg_start(data, sock, work + "/pg.log")
sh(PG + "pgbench", "-h", sock, "-U", "postgres", "-i", "-s", "8", "-q", "postgres")


def state(i):
    d = fetch(docs[0], docs[1 + i])
    A.cli("sync", "-endpoint", A.url, d, "s3://app/docs")
    if i:
        h = json.loads(s3.call("POST", "/_zeros3/v1/volume/open", json.dumps({"volume": vol, "mode": "write"}).encode()))["handle"]
        a, b = open(image[0], "rb"), open(image[1], "rb")
        off = n = 0
        while x := b.read(1 << 20):
            y = a.read(1 << 20)
            for k in range(0, len(x), 4096):
                if x[k:k + 4096] != y[k:k + 4096]:
                    s3.call("PUT", "/_zeros3/v1/volume/write", x[k:k + 4096], {"handle": h, "offset": off + k})
                    n += 4096
            off += len(x)
        sh(PG + "pgbench", "-h", sock, "-U", "postgres", "-t", "2000", "-c", "2", "postgres")
        return n


def send(series, kill=(), extra=()):
    """capture send; kill: seconds after which an attempt is killed. Wire bytes are only known of the last attempt."""
    cmd = [z, "capture", "send", "-from", A.url, "-to", B.url, *extra, series]
    for s in kill:
        p = subprocess.Popen(cmd, env=A.env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(s)
        p.send_signal(signal.SIGKILL)
        p.wait()
    r, t = A.cli(*cmd[1:])
    return json.loads(r), t


series, arcs, tars = None, [], []
for i in (0, 1):
    state(i)
    r, t = A.capture(*(["create", "-name", "app", "docs=s3://app/docs", "disk=volume:" + vol, "pg=tree:" + tree] if i == 0 else ["take", series]))
    series = r["series"]
    say(state=i, step="capture", s=round(t, 3), pause_us=r.get("pause_us"), files=[m.get("files") for m in r["members"]], logical_MB=[round(m["bytes"] / 1e6, 1) for m in r["members"]])
    # what an operator has without captures: the same state as files, in one compressed tar with a manifest
    ref = f"{work}/ref{i}"
    was = size(work + "/bs")
    if i == 0:
        r, t = send(series)
        again, t2 = send(series)
        say(state=i, step="send", s=round(t, 2), sent_MB=round(r["bytes_sent"] / 1e6, 2), wire_MB=round(r["wire_bytes"] / 1e6, 2), members=[round(m["bytes_sent"] / 1e6, 2) for m in r["members"]], again_s=round(t2, 3), again_chunks=again["chunks_sent"])
    else:
        r, t = send(series)
        say(state=i, step="send", s=round(t, 2), sent_MB=round(r["bytes_sent"] / 1e6, 2), wire_MB=round(r["wire_bytes"] / 1e6, 2), members=[round(m["bytes_sent"] / 1e6, 2) for m in r["members"]],
            store_grew_MB=round((size(work + "/bs") - was) / 1e6, 1))
    B0, B = B, C
    r, t = send(series, extra=("-wire-link-mbit", "100"))
    say(state=i, step="send with -wire-link-mbit 100 to a third server", s=round(t, 2), wire_MB=round(r["wire_bytes"] / 1e6, 2))
    B = B0
pg_stop(data)
A.stop()
C.stop()

for i in (0, 1):
    ref = f"{work}/ref{i}"
    r, t = sh(z, "capture", "restore", "-store", store, "-owners", "-out", ref, f"{series}@{i + 1}")
    say(state=i, step="restore from the first store", s=round(t, 2), MB=round(size(ref) / 1e6, 1))
    base = ["-base", arcs[0]] if i else []
    for c in ("gzip", "lzma"):
        a = f"{work}/{i}.{c}.tar"
        _, t = sh(z, "capture", "archive", "-store", store, "-compression", c, *(["-base", f"{work}/0.{c}.tar"] if i else []), "-out", a, f"{series}@{i + 1}")
        say(state=i, step="archive " + c, s=round(t, 2), MB=round(os.path.getsize(a) / 1e6, 2))
        arcs.append(a)
    t0 = time.monotonic()
    sh("sh", "-c", f"cd {ref} && find . -type f -print0 | xargs -0 sha256sum > {work}/{i}.sums && tar -cS . | xz -1 -T4 > {work}/{i}.tar.xz")
    say(state=i, step="tar.xz -1 and sha256sum of the files", s=round(time.monotonic() - t0, 2), MB=round(os.path.getsize(f"{work}/{i}.tar.xz") / 1e6, 2))
want = [tree_sums(f"{work}/ref{i}") for i in (0, 1)]

# The first store is gone. The copy, stopped, and the archives give everything back.
shutil.rmtree(store)
A = None
B.stop()
bstore = work + "/bs/b"
bad = 0
for i in (0, 1):
    for what, src, stage in (("the second store", ["-store", bstore], None), ("gzip archives", sum((["-from", f"{work}/{k}.gzip.tar"] for k in range(i + 1)), []), None),
                             ("lzma archives", sum((["-from", f"{work}/{k}.lzma.tar"] for k in range(i + 1)), []), None)):
        d = work + "/r"
        pk = Peak(d, d + ".restoring-*")
        r, t = sh(z, "capture", "restore", *src, "-owners", "-out", d, f"{series}@{i + 1}")
        top = pk.end()
        ok = tree_sums(d) == want[i]
        bad += not ok
        say(state=i, step="restore all from " + what, s=round(t, 2), equal=ok, peak_over_result=round(top / size(d), 3))
        shutil.rmtree(d)
    t0 = time.monotonic()
    os.makedirs(work + "/r")
    sh("sh", "-c", f"cd {work}/r && xz -dc {work}/{i}.tar.xz | tar -xS && sha256sum --quiet -c {work}/{i}.sums && sync -f .")
    say(state=i, step="unpack tar.xz, sha256sum -c, sync", s=round(time.monotonic() - t0, 2))
    shutil.rmtree(work + "/r")
part = sorted(k for k in want[1] if k.startswith("docs/"))[len(want[1]) // 3].split("/")[1]
for what, src in (("the second store", ["-store", bstore]), ("lzma archives", ["-from", f"{work}/0.lzma.tar", "-from", f"{work}/1.lzma.tar"])):
    r, t = sh(z, "capture", "restore", *src, "-out", work + "/r", series, "docs/" + part) if os.path.isdir(f"{work}/ref1/docs/{part}") else sh(z, "capture", "restore", *src, "-out", work + "/r", series, "docs")
    say(step=f"restore docs/{part} from " + what, s=round(t, 2), files=json.loads(r)["members"][0]["files"])
    shutil.rmtree(work + "/r")

# Killed restores.
for what, src in (("the second store", ["-store", bstore]), ("lzma archives", ["-from", f"{work}/0.lzma.tar", "-from", f"{work}/1.lzma.tar"])):
    cmd = [z, "capture", "restore", *src, "-owners", "-out", work + "/r", series]
    _, whole = sh(*cmd)
    shutil.rmtree(work + "/r")
    rng, spent = random.Random(5), 0
    for k in range(3):
        p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        x = whole * (0.25 + 0.25 * rng.random())
        time.sleep(x)
        p.kill()
        p.wait()
        spent += x
        if os.path.exists(work + "/r"):
            break
    if not os.path.exists(work + "/r"):
        r, t = sh(*cmd)
        r = json.loads(r)
        say(step="restore killed 3 times, from " + what, uninterrupted_s=round(whole, 2), attempts_s=round(spent, 2), last_s=round(t, 2), kept_MB=round(r["bytes_kept"] / 1e6, 1), written_MB=round(r["bytes_written"] / 1e6, 1), equal=tree_sums(work + "/r") == want[1])
    shutil.rmtree(work + "/r")
r, t = sh(z, "capture", "verify", "-store", bstore, series)
say(step="verify every byte", s=round(t, 2))
print("DIFFERENCES" if bad else "every restored file has the right digest")
