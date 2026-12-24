# oracle.py ZEROS3 WORKDIR SEED SECONDS [remote]: libnbd (an independent client) against a byte model.
# Random reads, writes, trims, zeroes, FUA, flushes and allocation queries of any alignment over several connections with
# requests in flight; snapshots of the volume in use; SIGKILL and clean stops of the server while gc and repack run.
# After a kill every sector must hold a value from its last covered flush or later. `remote` goes through `zeros3 nbd`.
# Needs python3-libnbd: run with the Python it is built for (3.12 on Ubuntu 24.04).
import json, os, random, shutil, signal, subprocess, sys, time
import nbd

Z, W, SEED, SECS = sys.argv[1], sys.argv[2], int(sys.argv[3]), float(sys.argv[4])
REMOTE = "remote" in sys.argv[5:]
PORT = 20000 + SEED % 10000
EP = f"http://127.0.0.1:{PORT}"
rng = random.Random(SEED)
shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
SOCK, SRVSOCK, LOG = W + "/a.sock", W + "/s.sock", open(W + "/log", "a")
SIZE = 24 * 1024 * 1024 + 1234
count = dict(ops=0, kills=0, stops=0, drops=0, snaps=0, maps=0, rolled_back=0)

def cli(*a):
    r = subprocess.run([Z, *a], capture_output=True, text=True)
    if r.returncode: raise RuntimeError(f"{a}: {r.stderr}")
    return r.stdout

def wait_sock(p):
    for _ in range(400):
        if os.path.exists(p): return
        time.sleep(0.02)
    raise RuntimeError("no socket " + p)

procs = []
def up():
    s = subprocess.Popen([Z, "serve", "-store", W + "/st", "-addr", f"127.0.0.1:{PORT}", "-nbd", SRVSOCK if REMOTE else SOCK, "-nbd-write",
                          "-maintenance", "all", "-maintenance-interval", "1s"], stderr=LOG)
    procs[:] = [s]
    wait_sock(SRVSOCK if REMOTE else SOCK)
    for _ in range(400):
        try: cli("volume", "list", "-endpoint", EP); break
        except RuntimeError: time.sleep(0.02)
    if REMOTE and VOL:
        procs.append(subprocess.Popen([Z, "nbd", "-endpoint", EP, "-listen", SOCK, "-write", VOL], stderr=LOG))
        wait_sock(SOCK)

def halt(kill):
    # a clean stop ends the adapter first, a kill takes the server from under it
    for p in (procs if kill else reversed(procs)):
        p.send_signal(signal.SIGKILL if kill else signal.SIGTERM); p.wait()
    for p in (SOCK, SRVSOCK):
        if kill and os.path.exists(p) and REMOTE: os.remove(p)   # so that wait_sock waits for the new one

def conn(name):
    h = nbd.NBD()
    h.add_meta_context("base:allocation")
    h.set_export_name(name)
    h.connect_unix(SOCK)
    return h

VOL = None
up()
VOL = json.loads(cli("volume", "create", "-endpoint", EP, "-size", str(SIZE)))["volume"]
if REMOTE: halt(False); up()

cur = bytearray(SIZE)       # every acknowledged edit
# For the crash check: per 512-byte sector, the values it may have after a kill: what the last covering flush saw, and all later ones.
S = 512
alts = {}                   # sector -> [bytes] since the last flush, oldest (flushed) first

def note(off, n, new):
    for s in range(off // S, (off + n - 1) // S + 1):
        a, b = s * S, min((s + 1) * S, SIZE)
        if s not in alts: alts[s] = [bytes(cur[a:b])]
    cur[off:off + n] = new
    for s in range(off // S, (off + n - 1) // S + 1):
        alts[s].append(bytes(cur[s * S:min((s + 1) * S, SIZE)]))

def rnd():
    k = rng.random()
    off = rng.randrange(SIZE)
    if k < .5: off, n = off // 4096 * 4096, 4096 * rng.randint(1, 16)
    elif k < .7: off, n = off // 512 * 512, 512 * rng.randint(1, 8)
    elif k < .95: n = rng.randint(1, 20000)
    else: n = rng.randint(1 << 20, 5 << 20)
    return off, min(n, SIZE - off)

def check_all(name, want, what):
    h = conn(name)
    got = bytearray()
    while len(got) < SIZE: got += h.pread(min(3 << 20, SIZE - len(got)), len(got))
    if got != want:
        i = next(i for i in range(SIZE) if got[i] != want[i])
        raise SystemExit(f"FAIL seed {SEED}: {what}: differs from byte {i}")
    h.shutdown()

def check_map(h):
    holes = []
    pos = 0
    def cb(ctx, off, ents, err):
        nonlocal pos
        for n, f in zip(ents[::2], ents[1::2]):
            if f & 2: holes.append((off, n))
            off += n
        pos = off
    while pos < SIZE:
        at = pos
        h.block_status(min(SIZE - pos, 1 << 30), pos, cb)
        assert pos > at
    for off, n in holes:
        if any(cur[off:off + n]): raise SystemExit(f"FAIL seed {SEED}: {off}+{n} is said to be zero")
    count["maps"] += 1

snaps = {}
end = time.time() + SECS
while time.time() < end:
    conns = [conn(VOL) for _ in range(rng.randint(1, 4))]
    if not all(c.can_multi_conn() for c in conns): raise SystemExit("no multi-conn")
    for _ in range(rng.randint(3, 25)):
        # A batch in flight over all connections, disjoint ranges.
        batch, used = [], []
        for _ in range(rng.randint(1, 24)):
            off, n = rnd()
            if any(off < b and a < off + n for a, b in used): continue
            used.append((off, off + n))
            h, k = rng.choice(conns), rng.random()
            fua = nbd.CMD_FLAG_FUA if rng.random() < .05 else 0
            if k < .35:
                b = nbd.Buffer(n); batch.append((h, h.aio_pread(b, off), "r", off, n, b, 0))
            elif k < .8:
                d = rng.randbytes(n) if rng.random() < .8 else bytes(n)
                batch.append((h, h.aio_pwrite(d, off, flags=fua), "w", off, n, d, fua))
            elif k < .9:
                fl = rng.choice([0, nbd.CMD_FLAG_NO_HOLE, nbd.CMD_FLAG_FAST_ZERO])
                batch.append((h, h.aio_zero(n, off, flags=fl | fua), "z", off, n, None, fua))
            elif n >= 4096:
                batch.append((h, h.aio_trim(n, off, flags=fua), "t", off, n, None, fua))
        for h, ck, k, off, n, d, fua in batch:
            while not h.aio_command_completed(ck): h.poll(-1)
            count["ops"] += 1
            if k == "r":
                if d.to_bytearray() != cur[off:off + n]: raise SystemExit(f"FAIL seed {SEED}: read {off}+{n}")
            elif k == "t":   # what trim leaves is not promised: read it, and hold the volume to that
                note(off, n, h.pread(n, off))
            else: note(off, n, d if k == "w" else bytes(n))
            if fua:
                for s in range(off // S, (off + n - 1) // S + 1): alts[s] = [bytes(cur[s * S:min((s + 1) * S, SIZE)])]
        if rng.random() < .25:
            rng.choice(conns).flush(); alts.clear()
        if rng.random() < .1: check_map(conns[0])
        if rng.random() < .06:
            g = json.loads(cli("volume", "publish", "-endpoint", EP, VOL))["generation"]
            snaps[g] = bytes(cur); alts.clear(); count["snaps"] += 1
    k = rng.random()
    if k < .3:
        for c in conns: c.shutdown()
        alts.clear()
        check_all(VOL + "@head", cur, "after a disconnect"); count["drops"] += 1
    elif k < .5:                       # clients vanish: nothing acknowledged is lost
        conns = c = h = batch = None; alts.clear(); count["drops"] += 1
    elif k < .75:
        halt(False); conns = c = h = batch = None
        alts.clear(); count["stops"] += 1; up()
    else:
        halt(True); count["kills"] += 1
        try: conns[0].pread(1, 0); conns[0].flush(); raise SystemExit("a dead server answered")
        except nbd.Error: pass
        conns = c = h = batch = None
        up()
        h = conn(VOL)
        for s, vals in alts.items():
            a, b = s * S, min((s + 1) * S, SIZE)
            got = bytes(h.pread(b - a, a))
            if got not in vals: raise SystemExit(f"FAIL seed {SEED}: sector {s} after a kill is none of {len(vals)} values")
            if got != vals[-1]: count["rolled_back"] += 1
            cur[a:b] = got
        alts.clear(); h.shutdown(); h = None
    check_all(VOL, cur, "reopened")
    for g in rng.sample(sorted(snaps), min(2, len(snaps))): check_all(f"{VOL}@{g}", snaps[g], f"generation {g}")
for g in snaps: check_all(f"{VOL}@{g}", snaps[g], f"generation {g}")
halt(False)
raw = W + "/x.raw"
cli("volume", "export", "-store", W + "/st", "-out", raw, VOL)
if open(raw, "rb").read() != cur: raise SystemExit("FAIL: native export differs")
v = json.loads(cli("verify", "-deep", "-json", "-store", W + "/st"))
if v["missing"] or v["corrupt"] or v["invalid"] or v["issues"]: raise SystemExit(f"FAIL: verify {v}")
shutil.rmtree(W)
print("exact", "remote" if REMOTE else "in-process", f"seed={SEED}", count)
