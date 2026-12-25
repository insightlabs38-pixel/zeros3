#!/usr/bin/env python3
"""holdout.py WORK ZEROS3 PIN RESTIC RELAY fetch | run SET MBIT ROUND ARM | restore ...: see HOLDOUT.md. Rows go to WORK/rows.jsonl."""
import hashlib, json, os, resource, shutil, signal, socket, stat, subprocess, sys, time, urllib.request, zipfile

W, Z, PIN, RESTIC, RELAY = [os.path.abspath(p) for p in sys.argv[1:6]]
P, R, C = 9931, 9932, 9933  # server or daemon, relay, its counters
ENV = dict(os.environ, AWS_ACCESS_KEY_ID="testkey", AWS_SECRET_ACCESS_KEY="testsecret0123456789", RESTIC_PASSWORD="x", AWS_REGION="us-east-1")
SETS = {"small": ("ansible", ["11.1.0", "11.2.0", "11.3.0", "11.4.0", "11.5.0"]), "large": ("opencv-python-headless", ["4.10.0.84", "4.11.0.86", "4.12.0.88"])}


def listing(top):  # everything about a directory that a backup should keep
    out, first = {}, {}
    for d, ds, fs in os.walk(top):
        for n in [""] * (d == top) + ds + fs:
            p = os.path.join(d, n) if n else top
            st, rel = os.lstat(p), os.path.relpath(p, top)
            m = st.st_mode
            h = hashlib.sha256(open(p, "rb").read()).hexdigest() if stat.S_ISREG(m) else os.readlink(p) if stat.S_ISLNK(m) else ""
            xs = {k: os.getxattr(p, k, follow_symlinks=False).hex() for k in os.listxattr(p, follow_symlinks=False) if k != "user.zeros3.generation"}
            out[rel] = [m, h, st.st_uid, st.st_gid, st.st_mtime_ns, st.st_rdev if stat.S_ISCHR(m) or stat.S_ISBLK(m) else 0, xs,
                        first.setdefault(st.st_ino, rel) if stat.S_ISREG(m) else ""]
    # the first name of a file by order of names, whatever order the directory gives
    names = {}
    for rel in sorted(out):
        if out[rel][7]:
            out[rel][7] = names.setdefault(out[rel][7], rel)
    return out


def fetch(only=""):
    for name, (pkg, versions) in SETS.items():
        if only not in ("", name):
            continue
        prev = None
        for i, v in enumerate(versions):
            meta = json.load(urllib.request.urlopen("https://pypi.org/pypi/%s/%s/json" % (pkg, v)))
            url = [u for u in meta["urls"] if u["filename"].endswith("none-any.whl") or "manylinux" in u["filename"] and "x86_64" in u["filename"]][0]
            f = os.path.join(W, url["filename"])
            urllib.request.urlretrieve(url["url"], f)
            assert hashlib.sha256(open(f, "rb").read()).hexdigest() == url["digests"]["sha256"]
            d = os.path.join(W, name, str(i))
            os.makedirs(d)
            subprocess.run(["unzip", "-q", f, "-d", d], check=True)
            if prev:  # equal files keep their times
                for x, _, fs in os.walk(d):
                    for n in fs:
                        a, b = os.path.join(x, n), os.path.join(prev, os.path.relpath(os.path.join(x, n), d))
                        if os.path.isfile(b) and os.path.getsize(a) == os.path.getsize(b) and open(a, "rb").read() == open(b, "rb").read():
                            shutil.copystat(b, a)
            prev = d
            print(name, v, url["filename"], url["digests"]["sha256"], flush=True)
    if only in ("", "system"):
        system()
    for name in [only] if only else list(SETS) + ["system"]:
        for i in range(len(os.listdir(os.path.join(W, name)))):
            json.dump(listing(os.path.join(W, name, str(i))), open(os.path.join(W, "%s-%d.json" % (name, i)), "w"))


def system():
    for i, extra in enumerate([[], ["--include=iputils-ping,acl,systemd"]]):
        d = os.path.join(W, "system", str(i))
        os.makedirs(os.path.dirname(d), exist_ok=True)
        subprocess.run(["debootstrap", "--variant=minbase", *extra, "noble", d, "http://archive.ubuntu.com/ubuntu"], check=True, stdout=open(W + "/debootstrap.log", "a"))
    d = os.path.join(W, "system/1")
    subprocess.run(["setfacl", "-m", "u:1234:rwx", d + "/srv"], check=False)
    os.setxattr(d + "/etc/hostname" if os.path.exists(d + "/etc/hostname") else d + "/etc/passwd", "user.note", b"kept\0")
    os.mkfifo(d + "/run/pipe", 0o600)


def states(name):
    return sorted((os.path.join(W, name, x) for x in os.listdir(os.path.join(W, name))), key=lambda p: int(os.path.basename(p)))


def wait(port):
    while True:
        try:
            return socket.create_connection(("127.0.0.1", port)).close()
        except OSError:
            time.sleep(0.01)


def count():
    a = urllib.request.urlopen("http://127.0.0.1:%d/count" % C).read().split()
    return int(a[0]) + int(a[1])


def timed(args, **kw):
    u0, t0 = resource.getrusage(resource.RUSAGE_CHILDREN), time.time()
    n0 = count() if kw.pop("wire", True) else None
    r = subprocess.run(args, env=ENV, capture_output=True, **kw)
    wall, u1 = time.time() - t0, resource.getrusage(resource.RUSAGE_CHILDREN)
    if r.returncode not in kw.get("ok", [0]):
        sys.exit("%s: %s" % (args, r.stderr.decode()[-1500:]))
    return dict(wall=round(wall, 3), cpu=round(u1.ru_utime + u1.ru_stime - u0.ru_utime - u0.ru_stime, 3), wire=count() - n0 if n0 is not None else None), r.stdout


def cpu_of(p):
    f = open("/proc/%d/stat" % p.pid).read().rsplit(")", 1)[1].split()
    return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")


def du(p):
    return int(subprocess.run(["du", "-s", "--block-size=1", p], capture_output=True, text=True).stdout.split()[0])


def run(name, mbit, rnd, arm):
    top = os.path.join(W, "work")
    shutil.rmtree(top, ignore_errors=True)
    os.makedirs(top)
    store, kids = top + "/store", []

    def spawn(*a):
        p = subprocess.Popen(a, env=ENV, stdout=open(top + "/log", "a"), stderr=subprocess.STDOUT)
        kids.append(p)
        return p
    row = lambda **k: open(W + "/rows.jsonl", "a").write(json.dumps(dict(set=name, mbit=mbit, round=rnd, arm=arm, **k)) + "\n")
    exe = PIN if arm in ("objects", "offline") else Z
    url = "http://127.0.0.1:%d" % R
    try:
        srv = None
        if arm == "rsync":
            os.makedirs(top + "/dst")
            open(top + "/rsyncd.conf", "w").write("use chroot = no\nuid = 0\ngid = 0\n[m]\npath = %s/dst\nread only = no\n" % top)
            srv = spawn("rsync", "--daemon", "--no-detach", "--port=%d" % P, "--config=" + top + "/rsyncd.conf")
        elif arm != "offline":
            srv = spawn(exe, "serve", "-store", store, "-addr", "127.0.0.1:%d" % P, "-access-key", "testkey", "-secret-key", "testsecret0123456789", "-region", "us-east-1")
        if srv:
            wait(P)
            spawn(RELAY, "127.0.0.1:%d" % R, "127.0.0.1:%d" % P, "127.0.0.1:%d" % C, str(mbit))
            wait(C)
            wait(R)
        ss, tree, prev = states(name), None, None
        if arm == "restic":
            timed([RESTIC, "-q", "--cache-dir", top + "/rc", "-r", "s3:%s/restic" % url, "init"])
        for i, d in enumerate(ss + ss[-1:]):
            step = "same" if i == len(ss) else str(i)
            s0 = cpu_of(srv) if srv else 0
            if arm in ("tree", "tree2"):
                far = ["-endpoint", url, "-map-cache", top + "/maps"] + (["-wire-link-mbit", str(mbit)] if mbit else [])
                m, out = timed([Z, "tree", "import", *far, d] if tree is None else [Z, "tree", "sync", *far, d, tree])
                tree = json.loads(out)["root"]["tree"]
            elif arm == "restic":
                m, out = timed([RESTIC, "-q", "--cache-dir", top + "/rc", "-r", "s3:%s/restic" % url, "backup", "."], cwd=d)
            elif arm == "objects":
                if i == 0:
                    subprocess.run([RESTIC, "-q", "-r", "s3:%s/objects/other" % url, "init"], env=ENV, check=True, capture_output=True)  # makes the bucket
                m, out = timed([PIN, "sync", "-endpoint", url, d, "s3://objects/data"])
            elif arm == "offline":
                skip = ["-skip-special"] if name == "system" else []
                m, out = timed([PIN, "tree", "import", *skip, "-store", store, d] if tree is None else [PIN, "tree", "sync", *skip, "-store", store, d, tree], wire=False)
                tree = json.loads(out)["root"]["tree"]
            else:
                link = ["--link-dest=/%s" % prev] if prev else []
                m, out = timed(["rsync", "-aHAX", "--numeric-ids", *(["-z"] if mbit else []), *link, d + "/", "rsync://127.0.0.1:%d/m/%d/" % (R, i)])
                prev = str(i)
            row(step=step, server_cpu=round(cpu_of(srv) - s0, 2) if srv else 0, **m)
        place = top + "/dst" if arm == "rsync" else store
        row(step="store", bytes=du(place))
        # out again, and compared
        want = json.load(open(os.path.join(W, "%s-%d.json" % (name, len(ss) - 1))))
        out = top + "/out"
        if arm in ("tree", "tree2"):
            m, _ = timed([Z, "tree", "export", "-endpoint", url, "-owners", *(["-wire-link-mbit", str(mbit)] if mbit else []), "-out", out, tree])
        elif arm == "restic":
            m, _ = timed([RESTIC, "-q", "--cache-dir", top + "/rc", "-r", "s3:%s/restic" % url, "restore", "latest", "--target", out])
        elif arm == "offline":
            m, _ = timed([PIN, "tree", "export", "-store", store, "-owners", "-out", out, tree], wire=False)
        else:
            m = None
        if m:
            got = listing(out)
            bad = sorted(p for p in want.keys() | got.keys() if want.get(p) != got.get(p) and not (arm == "restic" and p == "."))
            row(step="restore", differ=len(bad), example=[[p, want.get(p), got.get(p)] for p in bad[:3]], **m)
        if arm == "tree" and mbit == 0 and rnd == 0:  # every generation
            for i in range(len(ss)):
                shutil.rmtree(out, ignore_errors=True)
                timed([Z, "tree", "export", "-endpoint", url, "-owners", "-gen", str(i + 1), "-out", out, tree])
                want, got = json.load(open(os.path.join(W, "%s-%d.json" % (name, i)))), listing(out)
                row(step="generation", generation=i + 1, paths=len(want), differ=sum(want.get(p) != got.get(p) for p in want.keys() | got.keys()))
        for p in kids:
            p.terminate()
            p.wait()
        if arm != "rsync":
            subprocess.run([exe, "repack", "-store", store, "-apply"], capture_output=True, check=True)
            row(step="settled", bytes=du(store))
            if arm in ("tree", "restic"):
                subprocess.run([exe, "verify", "-store", store, "-deep"], capture_output=True, check=True)
    finally:
        for p in kids:
            if p.poll() is None:
                p.kill()


if sys.argv[6] == "fetch":
    fetch(*sys.argv[7:])  # a name of a set: only that
else:
    run(sys.argv[7], int(sys.argv[8]), int(sys.argv[9]), sys.argv[10])
