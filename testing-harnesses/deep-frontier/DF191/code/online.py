#!/usr/bin/env python3
"""online.py SRC WORK OWNER...  one owner's prefix, lost with all versions, comes back while a neighbour reads and writes.
WORK has z (the engine), lab (DF187's and this directory's lab tests) and pin (the pin's engine). SRC: packages as fetch.py of DF187
leaves them, or MANY=N for a synthetic scope. ROUNDS (3). A line of JSON per arm: medians."""
import json, os, shutil, signal, socket, statistics, subprocess, sys, time

for k in [k for k in os.environ if k.startswith("AWS_")]:
    del os.environ[k]
src, work, owners = sys.argv[1], sys.argv[2], sys.argv[3:]
rounds = int(os.environ.get("ROUNDS", 3))
at = lambda *n: os.path.join(work, *n)
z, pin, lab = at("z"), at("pin"), at("lab")
size = lambda d: int(subprocess.check_output(["du", "-sB1", d]).split()[0])
tick = os.sysconf("SC_CLK_TCK")


def run(*cmd, **env):
    t = time.time()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=open(at("err"), "w+"), env=dict(os.environ, **env), cwd=work)
    out = p.stdout.read().decode()
    _, st, ru = os.wait4(p.pid, 0)
    if st:
        sys.exit("%s: %s %s" % (cmd, out[-2000:], open(at("err")).read()[-2000:]))
    return dict(wall=time.time() - t, cpu=ru.ru_utime + ru.ru_stime, mem=ru.ru_maxrss / 1024, out=out)


def test(name, **env):
    r = run(lab, "-test.run", "^%s$" % name, "-test.v", "-test.timeout", "20m", **env)
    assert "--- PASS" in r["out"], r["out"]
    return r["out"]


def rm(*names):
    for n in names:
        shutil.rmtree(at(n), ignore_errors=True)
        if os.path.exists(at(n)):
            os.remove(at(n))


class Server:
    def __init__(self, exe, store, port):
        self.ep = "http://127.0.0.1:%d" % port
        self.p = subprocess.Popen([exe, "serve", "-store", store, "-addr", "127.0.0.1:%d" % port], stdout=subprocess.DEVNULL, stderr=open(at("serve.log"), "a"))
        while True:
            try:
                socket.create_connection(("127.0.0.1", port), 1).close()
                break
            except OSError:
                assert self.p.poll() is None, open(at("serve.log")).read()[-2000:]
                time.sleep(0.002)

    def use(self):
        f = open("/proc/%d/stat" % self.p.pid).read().rsplit(")", 1)[1].split()
        peak = [l for l in open("/proc/%d/status" % self.p.pid) if l.startswith("VmHWM")][0].split()[1]
        return (int(f[11]) + int(f[12])) / tick, int(peak) / 1024

    def stop(self):
        self.p.send_signal(signal.SIGTERM)
        assert self.p.wait() == 0


def beside(ep, fn):
    """runs fn while the neighbour works; its numbers"""
    rm("until")
    n = subprocess.Popen([lab, "-test.run", "^TestLab191Neighbour$", "-test.v"], stdout=subprocess.PIPE, env=dict(os.environ, EP=ep, UNTIL=at("until")), cwd=work)
    time.sleep(0.7)
    r = fn()
    time.sleep(0.3)
    open(at("until"), "w").close()
    out = n.communicate()[0].decode()
    return dict(r, **json.loads(out.split("LOAD ")[1].split("\n")[0]))


def state(ep, scope):
    return json.loads(run(z, "archive", "create", "-endpoint", ep, "-scope", scope, "-plan")["out"])["roots"][0]["state_sha256"]


rm("store")
if os.environ.get("MANY"):
    test("TestLab191Many", MANY=at("store"), N=os.environ["MANY"])
else:
    test("TestScopeLabLoad", SRC=src, STORE=at("store"))
test("TestLab191Base", NEIGHBOUR=at("store"))
run(z, "repack", "-store", at("store"), "-apply")
print(json.dumps(dict(store=size(at("store")))), flush=True)
for o in owners:
    scope = "s3://apps/" + o
    rm("lzma.tar", "gzip.tar", "deleted", "collected")
    for how in ("lzma", "gzip"):
        st = json.loads(run(z, "archive", "create", "-store", at("store"), "-scope", scope, "-compression", how, "-out", at(how + ".tar"))["out"])
    want = st["roots"][0]["state_sha256"]
    print(json.dumps(dict(owner=o, content=st["content_bytes"], versions=st["roots"][0]["versions"], objects=st["roots"][1]["objects"],
                          lzma=os.path.getsize(at("lzma.tar")), gzip=os.path.getsize(at("gzip.tar")))), flush=True)
    run("cp", "-a", at("store"), at("deleted"))
    test("TestLab191Lose", OWNER=o, STORE=at("deleted"))
    run("cp", "-a", at("deleted"), at("collected"))
    run(z, "gc", "-store", at("collected"), "-apply")
    run(z, "repack", "-store", at("collected"), "-apply", "-max-live-percent", "100")
    rows = {}
    for r in range(rounds):
        for base in ("collected", "deleted"):
            for arm in os.environ.get("ARMS", "nothing,serving lzma,serving gzip,stopped lzma,stopped gzip,side store").split(","):
                if base == "deleted" and arm in ("nothing", "side store", "serving lzma", "stopped lzma"):
                    continue
                rm("s", "side")
                run("cp", "-a", at(base), at("s"))
                before = size(at("s"))
                old = arm.startswith("stopped") or arm == "side store"
                srv = [Server(pin if old else z, at("s"), 9191)]
                f = at(arm.split()[-1] + ".tar")

                def work_():
                    c0, _ = srv[0].use()
                    t = time.time()
                    more = {}
                    if arm == "nothing":
                        time.sleep(1.5)
                        i = dict(cpu=0, mem=0)
                    elif arm.startswith("serving"):
                        i = run(z, "archive", "import", "-endpoint", srv[0].ep, f)
                        res = json.loads(i["out"])
                        assert res["scopes"][0]["exact"], res
                        more = dict(sent=res["wire_bytes"], chunks=res["chunks_sent"])
                    elif arm.startswith("stopped"):
                        srv[0].stop()
                        c0 = 0
                        i = run(pin, "archive", "import", "-store", at("s"), f)
                        srv[0] = Server(pin, at("s"), 9191)
                    else:
                        i = run(pin, "archive", "import", "-store", at("side"), at("gzip.tar"))
                        b = Server(pin, at("side"), 9192)
                        j = run(pin, "replicate", "-recursive", "-from", b.ep, "-to", srv[0].ep, scope + "/", scope + "/")
                        i["cpu"] += j["cpu"] + b.use()[0]
                        b.stop()
                    wall = time.time() - t
                    c1, mem = srv[0].use()
                    return dict(wall=wall, client_cpu=i["cpu"], client_mb=i["mem"], server_cpu=c1 - c0, server_mb=mem, **more)

                m = beside(srv[0].ep, work_)
                if arm != "nothing":
                    got = state(srv[0].ep, scope)
                    assert (got == want) == (arm != "side store"), arm
                srv[0].stop()
                m["grown"] = size(at("s")) - before
                if r == 0 and arm != "nothing":
                    run(z, "verify", "-store", at("s"), "-deep")
                rows.setdefault((base, arm), []).append(m)
    for (base, arm), l in rows.items():
        m = {k: round(statistics.median(x[k] for x in l), 3) for k in l[0]}
        print(json.dumps(dict(owner=o, base=base, arm=arm, **m, walls=[round(x["wall"], 3) for x in l], write_gaps=[round(x["write_gap"], 1) for x in l])), flush=True)
