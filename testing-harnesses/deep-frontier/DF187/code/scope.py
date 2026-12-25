#!/usr/bin/env python3
"""scope.py TREE SRC WORK OWNER...  what it costs to give one owner's prefix, with its versions, to another store.
TREE: a checkout with lab_test.go.txt copied to zeros3_scopelab_test.go. Rounds from ROUNDS (3). One line of JSON per measurement."""
import json, os, resource, shutil, statistics, subprocess, sys, time

tree, src, work, owners = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
rounds = int(os.environ.get("ROUNDS", 3))
os.makedirs(work, exist_ok=True)
z, lab = os.path.join(work, "zeros3"), os.path.join(work, "lab")
if not os.environ.get("BUILT"):
    subprocess.check_call(["go", "build", "-o", z, "zeros3.go"], cwd=tree)
    subprocess.check_call(["go", "test", "-c", "-o", lab, "."], cwd=tree)
at = lambda *n: os.path.join(work, *n)
size = lambda d: int(subprocess.check_output(["du", "-sB1", d]).split()[0])


def run(*cmd, **env):
    """wall s, CPU s, peak MB, output"""
    t = time.time()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=dict(os.environ, **env), cwd=work)
    out, err = p.stdout.read(), p.stderr.read()
    _, st, ru = os.wait4(p.pid, 0)
    if st:
        sys.exit("%s: %s" % (cmd, (out + err).decode()[-2000:]))
    return time.time() - t, ru.ru_utime + ru.ru_stime, ru.ru_maxrss / 1024, out.decode()


def test(name, **env):
    r = run(lab, "-test.run", "^%s$" % name, "-test.v", "-test.timeout", "20m", **env)
    assert "--- PASS" in r[3], r[3]
    return r


def rm(*names):
    for n in names:
        shutil.rmtree(at(n), ignore_errors=True)
        if os.path.exists(at(n)):
            os.remove(at(n))


def add(rows, name, parts, **more):
    rows.setdefault(name, []).append(dict(wall=sum(p[0] for p in parts), cpu=sum(p[1] for p in parts), mem=max(p[2] for p in parts), **more))


rm("store")
load = test("TestScopeLabLoad", SRC=src, STORE=at("store"), SKIP_LAST="1")
print(json.dumps(dict(what="store", bytes=size(at("store")), load_s=round(load[0], 2))), flush=True)
for o in owners:
    rows = {}
    scope = "s3://apps/" + o
    for r in range(rounds):
        rm("copy", "dst", "a.tar", "g.tar", "gdst", "replay")
        plan = run(z, "archive", "create", "-store", at("store"), "-scope", scope, "-plan")
        p = json.loads(plan[3])
        add(rows, "plan", [plan], content=p["content_bytes"], versions=p["roots"][0].get("versions", 0), objects=p["roots"][1].get("objects", 0))
        for name, arch, dst, how in (("scope lzma", "a.tar", "dst", "lzma"), ("scope gzip", "g.tar", "gdst", "gzip")):
            c = run(z, "archive", "create", "-store", at("store"), "-scope", scope, "-compression", how, "-out", at(arch))
            i = run(z, "archive", "import", "-store", at(dst), at(arch))
            assert json.loads(i[3])["scopes"][0]["exact"]
            add(rows, name, [c, i], create=round(c[0], 3), moved=os.path.getsize(at(arch)), result=size(at(dst)), extra=os.path.getsize(at(arch)) + size(at(dst)))
        cp = run("cp", "-a", at("store"), at("copy"))
        peak = size(at("copy"))
        moved = peak
        ca = test("TestScopeLabCarve", OWNER=o, STORE=at("copy"))
        gc = run(z, "gc", "-store", at("copy"), "-apply")
        rp = run(z, "repack", "-store", at("copy"), "-apply", "-max-live-percent", "100")
        add(rows, "copy and carve", [cp, ca, gc, rp], moved=moved, result=size(at("copy")), extra=peak)
        re = test("TestScopeLabReplay", REPLAY=o, STORE=at("store"), DST=at("replay"))
        add(rows, "replay by a client (new IDs and times)", [re], result=size(at("replay")), extra=size(at("replay")), moved=0)
        if r == 0:
            for d in ("dst", "gdst", "copy"):
                s = test("TestScopeLabSame", SAME=o, A=at("store"), B=at(d))
                print(json.dumps(dict(owner=o, same=d, says=s[3].split("SAME ")[1].split("\n")[0])), flush=True)
    for name, l in rows.items():
        m = {k: statistics.median(x[k] for x in l) for k in l[0]}
        print(json.dumps(dict(owner=o, what=name, **{k: round(v, 3) for k, v in m.items()})), flush=True)

# The last release of every package comes, and each owner's archive follows on its first.
first = {}
for o in owners:
    rm(o + ".tar", o + "-dst")
    run(z, "archive", "create", "-store", at("store"), "-scope", "s3://apps/" + o, "-out", at(o + ".tar"))
    run(z, "archive", "import", "-store", at(o + "-dst"), at(o + ".tar"))
test("TestScopeLabLoad", SRC=src, STORE=at("store"), ONLY_LAST="1")
for o in owners:
    rm("n.tar")
    c = run(z, "archive", "create", "-store", at("store"), "-scope", "s3://apps/" + o, "-base", at(o + ".tar"), "-out", at("n.tar"))
    i = run(z, "archive", "import", "-store", at(o + "-dst"), at("n.tar"), at(o + ".tar"))
    x = json.loads(i[3])["scopes"][0]
    assert x["exact"]
    s = test("TestScopeLabSame", SAME=o, A=at("store"), B=at(o + "-dst"))
    print(json.dumps(dict(owner=o, what="next release on the first archive", moved=os.path.getsize(at("n.tar")), first=os.path.getsize(at(o + ".tar")),
                          create=round(c[0], 3), stopped=round(i[0], 3), versions=x["versions_added"], says=s[3].split("SAME ")[1].split("\n")[0])), flush=True)
