"""usage: replica.py PIN NEW WORKDIR SET changed|all|changed,all ROUND [ARM...]
One series of captures over successive releases: documents (every file of a source tree as an object), a disk (an ext4 image
that takes the changed files) and a file tree. One source store is made by the pin's engine; each arm brings its captures to
a server of its own, one at a time as they would appear. Traffic and requests are counted on both legs in a first pass; times and
CPU come from a second one without the relay. Then the source store is moved away and every capture is restored from the replica and
compared file by file.
  pin      capture send, both servers of the pin
  new      replica update -verify none
  proven   replica update -record: every capture is read back at the replica"""
import hashlib, json, os, shutil, subprocess, sys, urllib.request, zipfile
from lab import *

SETS = {  # documents, disk, tree: module and versions, the part below a directory; rewrite: how documents are stored each time
    "dev": dict(docs=("golang.org/toolchain", ["v0.0.1-go1.25.%d.linux-amd64" % i for i in (1, 2, 3)], "src/cmd"),
                disk=("golang.org/x/tools", ["v0.40.0", "v0.41.0", "v0.42.0"], ""), tree=("golang.org/x/net", ["v0.47.0", "v0.48.0", "v0.49.0"], "")),
    "held": dict(docs=("github.com/cilium/cilium", ["v1.18.0", "v1.18.1", "v1.18.2", "v1.18.3"], ""),
                 disk=("github.com/prometheus/prometheus", ["v0.304.0", "v0.305.0", "v0.306.0", "v0.307.0"], ""),
                 tree=("k8s.io/client-go", ["v0.34.0", "v0.34.1", "v0.34.2", "v0.34.3"], "")),
}
SRC = os.environ.get("DF181_SRC", "/root/df181/modules")


def fetch(mod, v, sub):
    d = f"{SRC}/{mod.replace('/', '_')}@{v}"
    if not os.path.isdir(d):
        os.makedirs(SRC, exist_ok=True)
        urllib.request.urlretrieve(f"https://proxy.golang.org/{mod}/@v/{v}.zip", d + ".zip")
        zipfile.ZipFile(d + ".zip").extractall(d + ".tmp")
        os.rename(f"{d}.tmp/{mod}@{v}", d)
        shutil.rmtree(d + ".tmp")
        os.unlink(d + ".zip")
    return os.path.join(d, sub) if sub else d


def files(d):
    return {os.path.relpath(os.path.join(p, f), d): os.path.join(p, f) for p, _, fs in os.walk(d) for f in fs}


def read(p):
    with open(p, "rb") as f:
        return f.read()


def sums(d):
    return {k: hashlib.sha256(read(v)).hexdigest() for k, v in files(d).items()}


def sh(*a, **kw):
    r = subprocess.run(a, capture_output=True, text=True, **kw)
    if r.returncode:
        raise RuntimeError(f"{a}: {r.stdout[-500:]} {r.stderr[-1500:]}")
    return r.stdout


def next_image(img, old, new):
    a, b, cmds = files(old), files(new), []
    for p, ds, _ in os.walk(new):
        for x in ds:
            r = os.path.relpath(os.path.join(p, x), new)
            if not os.path.isdir(os.path.join(old, r)):
                cmds.append(f'mkdir "/{r}"')
    for k in sorted(a.keys() - b.keys()):
        cmds.append(f'rm "/{k}"')
    for k in sorted(b):
        if k not in a or read(a[k]) != read(b[k]):
            cmds += ([f'rm "/{k}"'] if k in a else []) + [f'write "{b[k]}" "/{k}"']
    sh("debugfs", "-w", "-f", "/dev/stdin", img, input="\n".join(cmds) + "\n")


def make(pin, work, S, mode):
    """the source store: one capture for every version. mode: all (every document is written again) or changed"""
    store = work + "/a"
    img, vol, tree, series, want = work + "/disk.img", None, None, None, []
    n = len(S["docs"][1])
    dirs = {k: [fetch(m, v, sub) for v in vs] for k, (m, vs, sub) in S.items()}
    for i in range(n):
        if i == 0:
            sh("truncate", "-s", "640M", img)
            sh("mkfs.ext4", "-q", "-O", "^has_journal", "-E", "lazy_itable_init=0", "-d", dirs["disk"][0], img)
            tree = json.loads(sh(pin, "tree", "import", "-store", store, dirs["tree"][0]))["root"]["tree"]
            vol = json.loads(sh(pin, "volume", "import", "-store", store, img))["volume"]
            shutil.copyfile(img, img + ".old")
        else:
            next_image(img, dirs["disk"][i - 1], dirs["disk"][i])
            sh(pin, "tree", "sync", "-store", store, dirs["tree"][i], tree)
        A = Server(pin, store, 9201)
        if i == 0:
            s3(A, "PUT", "/app")
        else:
            h = json.loads(s3(A, "POST", "/_zeros3/v1/volume/open", json.dumps({"volume": vol, "mode": "write"}).encode()))["handle"]
            with open(img, "rb") as f, open(img + ".old", "r+b") as g:
                off = 0
                while x := f.read(1 << 20):
                    y = g.read(1 << 20)
                    for k in range(0, len(x), 4096) if x != y else ():
                        if x[k:k + 4096] != y[k:k + 4096]:
                            s3(A, "PUT", "/_zeros3/v1/volume/write", x[k:k + 4096], {"handle": h, "offset": off + k})
                    off += len(x)
            shutil.copyfile(img, img + ".old")
        now, was = files(dirs["docs"][i]), files(dirs["docs"][i - 1]) if i else {}
        if i == 0 or mode == "all":
            cli(pin, "sync", "-endpoint", A.url, dirs["docs"][i], "s3://app/docs")
        else:
            for k in now:
                if k not in was or read(now[k]) != read(was[k]):
                    s3(A, "PUT", "/app/docs/" + k, read(now[k]))
        for k in was.keys() - now.keys():
            s3(A, "DELETE", "/app/docs/" + k)
        if series is None:
            series = json.loads(cli(pin, "capture", "create", "-endpoint", A.url, "-name", "app", "docs=s3://app/docs", "disk=volume:" + vol, "conf=tree:" + tree)[0])["series"]
        else:
            cli(pin, "capture", "take", "-endpoint", A.url, series)
        A.stop()
        sh("cp", "-a", store, f"{store}{i + 1}")
        want.append((sums(dirs["docs"][i]), hashlib.sha256(read(img)).hexdigest(), sums(dirs["tree"][i])))
    return store, series, want


def compare(z, store, series, want, out):
    os.makedirs(out, exist_ok=True)
    for i, (docs, disk, conf) in enumerate(want):
        sh(z, "capture", "restore", "-store", store, "-out", f"{out}/{i}", f"{series}@{i + 1}")
        shutil.rmtree(f"{out}/{i}/docs/.zeros3")  # the restore's own catalog
        assert sums(f"{out}/{i}/docs") == docs, f"documents of capture {i + 1}"
        assert hashlib.sha256(read(f"{out}/{i}/disk.img")).hexdigest() == disk, f"disk of capture {i + 1}"
        assert sums(f"{out}/{i}/conf") == conf, f"tree of capture {i + 1}"
        shutil.rmtree(f"{out}/{i}")


def run(arm, pin, new, work, store, series, want, relay):
    """one capture after the other: the source is opened as it was after each"""
    z = pin if arm == "pin" else new
    B = Server(z, f"{work}/{arm}{int(relay)}", 9203)
    if relay:
        B.count()
    rows = []
    for i in range(1, len(want) + 1):
        A = Server(z, f"{store}{i}", 9202)
        if relay:
            A.count()
        s3(A, "GET", "/"), s3(B, "GET", "/")
        c0, d0, w0 = A.cpu(), B.cpu(), B.io()[1]
        if arm == "pin":
            out, m = cli(z, "capture", "send", "-from", A.via, "-to", B.via, series)
            r = json.loads(out)
        else:
            extra = ["-verify", "none"] if arm == "new" else ["-record", f"{work}/{arm}{int(relay)}.record"]
            out, m = cli(z, "replica", "update", "-from", A.via, "-to", B.via, *extra, series)
            r = json.loads(out)
            assert r["status"]["state"] == "current" and len(r["sent"]) == 1
            if arm == "proven":
                c, = r["checked"]
                assert c["damage"] == 0 and c["generation"] == i and c.get("since", 0) == i - 1
                m["proven"] = c["bytes"]
            r, = r["sent"]
        row = dict(arm=arm, state=i, content=r["bytes_sent"], wall=m["wall"], client_cpu=m["cpu"], source_cpu=round(A.cpu() - c0, 2),
                   replica_cpu=round(B.cpu() - d0, 2), written=B.io()[1] - w0, read_back=m.get("proven", 0))
        if relay:
            row.update(total(A.stats(), B.stats()))
        rows.append(row)
        A.stop()
    rows[-1].update(replica_peak_mib=round(B.peak()), replica_allocated=size(B.store), replica_files=len(files(B.store)))
    B.stop()
    return rows, B.store


if __name__ == "__main__":
    pin, new, work, name, modes, rnd = sys.argv[1:7]
    arms = sys.argv[7:] or ["pin", "new", "proven"]
    out = open(f"{work}.jsonl", "a")
    for mode in modes.split(","):
        w = f"{work}/{mode}"
        shutil.rmtree(w, ignore_errors=True)
        os.makedirs(w)
        store, series, want = make(pin, w, SETS[name], mode)
        order = arms[int(rnd) % len(arms):] + arms[:int(rnd) % len(arms)]
        kept = {}
        for relay in (True, False):
            for arm in order:
                rows, at = run(arm, pin, new, w, store, series, want, relay)
                kept[arm] = at
                for r in rows:
                    r.update(set=name, mode=mode, round=int(rnd), relay=relay)
                    print(json.dumps(r), flush=True)
                    out.write(json.dumps(r) + "\n")
        shutil.rmtree(store)
        for i in range(len(want)):
            shutil.rmtree(f"{store}{i + 1}")
        for arm in arms:
            compare(new, kept[arm], series, want, f"{w}/restored")
            compare(pin, kept[arm], series, want, f"{w}/restored")
        print(f"{mode}: every file of every capture is right, from {', '.join(arms)}, read by both engines", flush=True)
        shutil.rmtree(w)
