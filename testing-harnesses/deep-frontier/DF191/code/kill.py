#!/usr/bin/env python3
"""kill.py WORK OWNER ROUNDS  WORK as online.py leaves it. OWNER is restored while the server or the client is killed (SIGKILL) at a random time, four
times a round; then without a kill. After every restart each key of the scope that is there must have all its versions. One line in all."""
import json, os, random, shutil, signal, socket, subprocess, sys, time

for k in [k for k in os.environ if k.startswith("AWS_")]:
    del os.environ[k]
work, owner, rounds = sys.argv[1], sys.argv[2], int(sys.argv[3])
at = lambda *n: os.path.join(work, *n)
z, scope, ep = at("z"), "s3://apps/" + owner, "http://127.0.0.1:9193"
random.seed(191)


def out(*cmd):
    r = subprocess.run(cmd, capture_output=True, cwd=work)
    assert r.returncode == 0, (cmd, r.stderr[-1500:])
    return r.stdout


def serve():
    p = subprocess.Popen([z, "serve", "-store", at("k"), "-addr", "127.0.0.1:9193", "-maintenance", "gc", "-maintenance-interval", "1s"], stdout=subprocess.DEVNULL, stderr=open(at("kill.log"), "a"))
    while True:
        try:
            socket.create_connection(("127.0.0.1", 9193), 1).close()
            return p
        except OSError:
            assert p.poll() is None, "the server does not start"
            time.sleep(0.005)


def rows(*where):
    """versions of every key, by an archive's own listing"""
    if os.path.exists(at("p.tar")):
        os.remove(at("p.tar"))
    st = json.loads(out(z, "archive", "create", *where, "-scope", scope, "-compression", "off", "-out", at("p.tar")))
    n = {}
    for r in json.loads(out(z, "archive", "list", "-versions", at("p.tar"))):
        if "version_id" in r:
            n.setdefault(r["key"], []).append(r["version_id"])
    return n, st["roots"][0]["state_sha256"]


shutil.rmtree(at("kb"), ignore_errors=True)
shutil.copytree(at("store"), at("kb"))
want, state = rows("-store", at("store"))
a = at("k.tar")
if os.path.exists(a):
    os.remove(a)
out(z, "archive", "create", "-store", at("store"), "-scope", scope, "-compression", "gzip", "-out", a)
subprocess.check_output([at("lab"), "-test.run", "^TestLab191Lose$"], env=dict(os.environ, OWNER=owner, STORE=at("kb")))
out(z, "gc", "-store", at("kb"), "-apply")
out(z, "repack", "-store", at("kb"), "-apply", "-max-live-percent", "100")
kills = dict(server=0, client=0)
part = done = 0
for r in range(rounds):
    shutil.rmtree(at("k"), ignore_errors=True)
    shutil.copytree(at("kb"), at("k"))
    p = serve()
    for i in range(4):
        c = subprocess.Popen([z, "archive", "import", "-endpoint", ep, a], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, cwd=work)
        time.sleep(random.uniform(*map(float, os.environ.get("WHEN", "0.02,0.45").split(","))))
        if c.poll() is not None:
            done += 1
        if i % 2 == 0:
            p.kill(); p.wait(); c.wait()
            p = serve()
            kills["server"] += 1
        else:
            c.kill(); c.wait()
            kills["client"] += 1
        if subprocess.run([z, "archive", "create", "-endpoint", ep, "-scope", scope, "-plan"], capture_output=True).returncode == 0:
            have, _ = rows("-endpoint", ep)
            for k, v in have.items():
                assert v == want[k], ("half a key", k, len(v), len(want[k]))
            part += 0 < len(have) < len(want)
    res = json.loads(out(z, "archive", "import", "-endpoint", ep, a))
    assert res["scopes"][0]["exact"] and res["scopes"][0]["state_sha256"] == state
    p.send_signal(signal.SIGTERM)
    assert p.wait() == 0
    out(z, "verify", "-store", at("k"), "-deep")
print(json.dumps(dict(owner=owner, rounds=rounds, killed=kills, found_with_a_part=part, was_through_before_the_kill=done, versions=sum(map(len, want.values())), exact=True)))
