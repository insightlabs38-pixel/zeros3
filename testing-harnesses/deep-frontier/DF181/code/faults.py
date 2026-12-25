"""usage: faults.py PIN NEW WORKDIR SET SEED
What a replica costs away from the straight path. The series of replica.py, documents changed only where the releases differ.
  overlap   the replica has the documents already, as objects of its own, and no capture
  delay     the second capture with 10 ms added to every request of either server
  cut       the client is killed 6 times while the first capture goes, the server twice; content sent in all attempts
  damage    40 stored chunks altered in place: does a check name them, does a mend bring them back
  check     reading everything back: the server running (new), or stopped (the pin's `capture verify`)
  archive   the way without a second server: `archive create`, each on the one before; and its import"""
import random, signal
import replica
from replica import *

pin, new, work, name, seed = sys.argv[1:6]
rng = random.Random(int(seed))
shutil.rmtree(work, ignore_errors=True)
os.makedirs(work)
out = open(f"{work}.jsonl", "a")


def say(**k):
    k["set"] = name
    print(json.dumps(k), flush=True)
    out.write(json.dumps(k) + "\n")


S = SETS[name]
store, series, want = make(pin, work, S, "changed")
first = fetch(S["docs"][0], S["docs"][1][0], S["docs"][2])


def move(z, A, B, *extra):
    if z == pin:
        o, m = cli(z, "capture", "send", "-from", A.via, "-to", B.via, series)
        return json.loads(o), m
    o, m = cli(z, "replica", "update", "-from", A.via, "-to", B.via, *extra, series)
    return (json.loads(o)["sent"] or [dict(bytes_sent=0)])[0], m


A = Server(new, store + "1", 9302)
for z, arm in ((pin, "pin"), (new, "new")):
    B = Server(z, f"{work}/overlap-{arm}", 9303).count()
    s3(B, "PUT", "/mine")
    cli(z, "sync", "-endpoint", B.url, first, "s3://mine/other/place")
    B.stats()
    r, m = move(z, A, B, *(["-verify", "none"] if z == new else []))
    say(case="overlap", arm=arm, content=r["bytes_sent"], wall=m["wall"], **total(B.stats()))
    B.stop()
A.stop()

for z, arm in ((pin, "pin"), (new, "new"), (new, "proven")):
    A, B = Server(z, store + "1", 9302), Server(z, f"{work}/delay-{arm}", 9303)
    extra = ["-verify", "none"] if arm == "new" else ["-record", f"{work}/delay.record"]
    move(z, A, B, *extra)
    A.stop()
    A = Server(z, store + "2", 9302).count("10ms")
    B.count("10ms")
    r, m = move(z, A, B, *extra)
    t = total(A.stats(), B.stats())
    say(case="delay", arm=arm, wall=m["wall"], requests=t["requests"])
    A.stop(), B.stop()

for z, arm in ((pin, "pin"), (new, "new")):
    A, B = Server(z, store + "1", 9302), Server(z, f"{work}/cut-{arm}", 9303).count()
    cmd = [z, "capture", "send", "-from", A.url, "-to", B.via, series] if z == pin else [z, "replica", "update", "-from", A.url, "-to", B.via, series]
    sent = 0
    for k in range(6):
        p = subprocess.Popen(cmd, env=ENV, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(0.05 + 0.02 * k)
        if k in (2, 4):
            B.p.kill()
            B.p.wait()
        p.send_signal(signal.SIGKILL)
        p.wait()
        sent += total(B.stats())["chunks"]
        if k in (2, 4):
            B.relay.kill()
            B.relay.wait()
            B = Server(z, B.store, 9303).count()
    r, m = move(z, A, B)
    sent += total(B.stats())["chunks"]
    say(case="cut", arm=arm, last_attempt=r["bytes_sent"], all_attempts=sent, state=json.loads(cli(new, "capture", "show", "-endpoint", B.url, series)[0]).get("missing", "whole"))
    A.stop(), B.stop()
    compare(new, B.store, series, want[:1], f"{work}/restored")

A, B = Server(new, store, 9302), Server(new, f"{work}/damage", 9303)
o, m = cli(new, "replica", "update", "-from", A.url, "-to", B.url, "-record", f"{work}/damage.record", series)
say(case="history", captures=len(json.loads(o)["sent"]), wall=m["wall"])
o, m = cli(new, "replica", "verify", "-at", B.url, series)
say(case="check", arm="new, running", bytes=json.loads(o)["bytes"], wall=m["wall"], replica_cpu=B.cpu())
B.stop()
packs = [v for k, v in files(B.store).items() if k.startswith("packs/") and os.path.getsize(v) > 1 << 20]
for _ in range(40):
    p = rng.choice(packs)
    os.chmod(p, 0o600)
    with open(p, "r+b") as f:
        at = rng.randrange(4096, os.path.getsize(p) * 9 // 10)
        f.seek(at)
        b = f.read(64)
        f.seek(at)
        f.write(bytes(x ^ 0xA5 for x in b))
_, m = cli(pin, "capture", "verify", "-store", B.store, series, ok=False)
say(case="damage", arm="pin, stopped: capture verify", exit=m["code"], says=m["err"][-200:], wall=m["wall"])
B = Server(new, B.store, 9303)
o, m = cli(new, "replica", "status", "-from", A.url, "-to", B.url, series)
say(case="damage", arm="status alone", state=json.loads(o)["state"])
o, m = cli(new, "replica", "update", "-from", A.url, "-to", B.url, "-verify", "full", "-record", f"{work}/damage.record", series, ok=False)
say(case="damage", arm="update -verify full", exit=m["code"], damage=json.loads(o)["checked"][0]["damage"], wall=m["wall"])
B.count()
o, m = cli(new, "replica", "update", "-from", A.url, "-to", B.via, "-verify", "full", "-mend", "-record", f"{work}/damage.record", series)
c = json.loads(o)["checked"][0]
say(case="damage", arm="update -verify full -mend", exit=m["code"], damage=c["damage"], mended=c["mended"], wall=m["wall"], **total(B.stats()))
for i in range(1, len(want)):  # what only older captures need
    cli(new, "replica", "verify", "-at", B.url, f"{series}@{i}", ok=False)
A.stop(), B.stop()
sh(new, "capture", "restore", "-store", B.store, "-out", f"{work}/last", series)
shutil.rmtree(f"{work}/last/docs/.zeros3")
assert (sums(f"{work}/last/docs"), hashlib.sha256(read(f"{work}/last/disk.img")).hexdigest(), sums(f"{work}/last/conf")) == want[-1]
say(case="damage", arm="restored after the mend", equal=True)

last = Server(new, f"{work}/delay-new", 9303)
last.stop()
t0 = time.monotonic()
_, m = cli(pin, "capture", "verify", "-store", f"{work}/delay-new", series)
say(case="check", arm="pin, stopped", wall=m["wall"], cpu=m["cpu"])
prev = []
for codec in ("gzip", "lzma"):
    base = []
    for i in range(1, 3):
        f = f"{work}/{codec}{i}.tar"
        _, m = cli(pin, "capture", "archive", "-store", f"{store}{i}", "-compression", codec, *(x for b in base for x in ("-base", b)), "-out", f, series)
        _, v = cli(pin, "archive", "import", "-store", f"{work}/imported-{codec}", *base, f)
        say(case="archive", arm=codec, state=i, bytes=os.path.getsize(f), wall=m["wall"], cpu=m["cpu"], import_wall=v["wall"])
        base = [f]
shutil.rmtree(work)
