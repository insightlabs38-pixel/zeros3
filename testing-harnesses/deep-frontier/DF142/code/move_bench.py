#!/usr/bin/env python3
"""Move a stopped store S to a new directory D that becomes the writer; time to an exact, proven, durable destination.
Arms (one trial = a fresh copy of the store; charged steps only, rotated order per round):
  cp        cp -a; sync -f                              no proof, no ownership (not equal; the floor)
  cpdiff    cp -a; sync -f; drop D's pages; diff -r     strongest plain verified copy; no ownership
  cpdeep    cp -a; sync -f; zeros3 verify -deep D       the documented verified copy; no ownership
  managed   remote backup create; backup restore -mode owner   DF119 path over a loopback S3 remote (setup not charged)
  move      zeros3 handoff move                         candidate, ownership included
  move2     the same again                              A/A
  prepared  zeros3 handoff prepare (reported apart, the store may serve), then the move
  resume    a move killed once its copy is complete (not charged), then the rerun
usage: move_bench.py STORE OUT.jsonl ROUNDS warm|cold SCRATCH arm...   (env CAND, PIN)
"""
import json, os, shutil, socket, statistics, subprocess, sys, time

STORE, OUT, ROUNDS, CACHE, SCRATCH, ARMS = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4], sys.argv[5], sys.argv[6:]
CAND, PIN = os.environ["CAND"], os.environ["PIN"]
KEYS = ["-access-key", "AKIAZEROS3EXAMPLE01", "-secret-key", "zeros3exampleSecretKeyForM1TestingOnly01"]


def io():
    return {k: int(v) for k, v in (l.split(": ") for l in open("/proc/self/io"))}


def run(cmd, env=None):
    log = SCRATCH + "/last.out"
    t0, pid = time.monotonic(), os.fork()
    if pid == 0:
        fd = os.open(log, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o644)
        os.dup2(fd, 1), os.dup2(fd, 2)
        os.execvpe(cmd[0], cmd, env or os.environ)
    _, st, ru = os.wait4(pid, 0)
    wall, out = time.monotonic() - t0, open(log).read()
    if st:
        raise RuntimeError(f"{cmd}: {out[-800:]}")
    return out, {"wall_s": round(wall, 4), "cpu_s": round(ru.ru_utime + ru.ru_stime, 4), "rss_mb": ru.ru_maxrss >> 10,
                 "written_mb": round(ru.ru_oublock / 2048, 1), "read_mb": round(ru.ru_inblock / 2048, 1)}


def alloc(d):
    return sum(os.lstat(os.path.join(r, f)).st_blocks * 512 for r, _, fs in os.walk(d) for f in fs)


def drop(d):
    """Drop one tree's clean pages."""
    for r, _, fs in os.walk(d):
        for f in fs:
            fd = os.open(os.path.join(r, f), os.O_RDONLY)
            os.posix_fadvise(fd, 0, 0, os.POSIX_FADV_DONTNEED)
            os.close(fd)


def exact(a, b):
    skip = {"LOCK", "HANDOFF.json", "FORMAT.json", "segments.lock"}
    ls = lambda d: {os.path.relpath(os.path.join(r, f), d) for r, _, fs in os.walk(d) for f in fs} - skip
    return ls(a) == ls(b) and all(subprocess.run(["cmp", "-s", f"{a}/{f}", f"{b}/{f}"]).returncode == 0 for f in ls(a))


def trial(arm, rnd):
    t = f"{SCRATCH}/{arm}-{rnd}"
    S, D = t + "/S", t + "/D"
    os.makedirs(t)
    subprocess.check_call(["cp", "-a", STORE, S])
    subprocess.check_call(["sync", "-f", S])
    steps, pre, srv = [], None, None
    if arm == "managed":
        with socket.socket() as k:
            k.bind(("127.0.0.1", 0))
            port = k.getsockname()[1]
        srv = subprocess.Popen([PIN, "serve", "-store", t + "/remote", "-addr", f"127.0.0.1:{port}"] + KEYS, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        while socket.socket().connect_ex(("127.0.0.1", port)):
            time.sleep(0.02)
        env = dict(os.environ, ZEROS3_REMOTE_ACCESS_KEY_ID=KEYS[1], ZEROS3_REMOTE_SECRET_ACCESS_KEY=KEYS[3])
        subprocess.check_call(["curl", "-s", "-o", "/dev/null", "--user", f"{KEYS[1]}:{KEYS[3]}", "--aws-sigv4", "aws:amz:us-east-1:s3", "-X", "PUT", f"http://127.0.0.1:{port}/remote-packs"])
        run([PIN, "remote", "init", "-store", S, "-endpoint", f"http://127.0.0.1:{port}", "-bucket", "remote-packs", "-prefix", "p"], env)
        run([PIN, "remote", "manage", "-store", S, "-init", "-confirm-no-unmanaged-copies", "-apply"], env)
    move = [CAND, "handoff", "move", "-store", S, "-dest", D]
    if arm == "prepared":
        if CACHE == "cold":
            drop(S)
        pre = run([CAND, "handoff", "prepare", "-store", S, "-dest", D])[1]
    if arm == "resume":  # everything staged, then rerun as after a kill
        run([CAND, "handoff", "seal", "-store", S])
        p = subprocess.Popen(move, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        while p.poll() is None and not (os.path.exists(D + ".handoff/journal") and alloc(D + ".handoff") >= 0.98 * alloc(S)):
            time.sleep(0.002)
        p.kill(), p.wait()
        if os.path.exists(D):  # the move won the race: no trial
            shutil.rmtree(t)
            return None
    if CACHE == "cold":
        drop(S)
    rep = None
    if arm in ("cp", "cpdiff", "cpdeep"):
        steps.append(run(["cp", "-a", S, D])[1])
        steps.append(run(["sync", "-f", D])[1])
        if arm == "cpdiff":
            drop(D)
            steps.append(run(["diff", "-r", S, D])[1])
        if arm == "cpdeep":
            steps.append(run([PIN, "verify", "-store", D, "-deep"])[1])
    elif arm == "managed":
        steps.append(run([PIN, "remote", "backup", "create", "-store", S, "-dest", t + "/ART"], env)[1])
        steps.append(run([PIN, "remote", "backup", "restore", "-artifact", t + "/ART", "-dest", D, "-mode", "owner", "-previous-owner-stopped"], env)[1])
    else:
        out, st = run(move)
        steps.append(st)
        rep = json.loads(out)
    if srv:
        srv.terminate(), srv.wait()
    row = {"arm": arm, "round": rnd, "cache": CACHE, "store": os.path.basename(os.path.dirname(STORE)), "store_mb": round(alloc(S) / 2**20, 1),
           "wall_s": round(sum(s["wall_s"] for s in steps), 4), "cpu_s": round(sum(s["cpu_s"] for s in steps), 4), "rss_mb": max(s["rss_mb"] for s in steps),
           "written_mb": round(sum(s["written_mb"] for s in steps), 1), "extra_space_mb": round((alloc(t) - alloc(S) - alloc(D)) / 2**20, 1),
           "steps": steps, "prepare": pre, "report": rep}
    if arm != "managed":  # a managed owner adds its own registry state
        assert exact(S, D), arm
    shutil.rmtree(t)
    return row


rows = []
with open(OUT, "a") as f:
    for r in range(ROUNDS):
        for a in ARMS[r % len(ARMS):] + ARMS[:r % len(ARMS)]:
            row = trial(a, r)
            if row:
                rows.append(row)
                f.write(json.dumps(row) + "\n")
med = lambda a, k: statistics.median(x[k] for x in rows if x["arm"] == a)
print(f"{os.path.basename(os.path.dirname(STORE))} {rows[0]['store_mb']} MB {CACHE}")
for a in ARMS:
    n = [x for x in rows if x["arm"] == a]
    if n:
        w = sorted(x["wall_s"] for x in n)
        extra = f" prepare={statistics.median(x['prepare']['wall_s'] for x in n):.3f}s" if a == "prepared" else ""
        print(f"  {a:9} n={len(n)} wall={med(a,'wall_s'):.3f}s [{w[0]:.3f}-{w[-1]:.3f}] cpu={med(a,'cpu_s'):.2f}s rss={med(a,'rss_mb')}MB written={med(a,'written_mb')}MB extra={med(a,'extra_space_mb')}MB{extra}")
