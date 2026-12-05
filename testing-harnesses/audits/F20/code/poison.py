#!/usr/bin/env python3
"""F20 proof-aware reuse: poisoned plan-cache entries. A base store is built from the dev trace epochs 0..2 with an
optimize -apply after each epoch (warm cache), then epoch 3's writes are applied. Each variant copies that store,
damages its plan cache, runs optimize -apply, and then the exact read-back (every current and retained version of
the trace prefix) and verify -deep. The control variant damages nothing.
  swap      every entry's payload replaced by another same-kind entry's payload, re-framed with its own key and a
            valid CRC-32C (the frame proves integrity, not provenance)
  swapX     the same, for one kind X only
  trunc     every entry truncated to half
  garbage   64-hex-named files with random bytes, an unknown kind byte and a valid frame, and stray tmp files
  rmrace    the plan-cache directory is removed while the pass runs (after 0.5 s)
usage: python3 -I poison.py OUT_DIR [variant ...]"""
import json, os, random, shutil, struct, subprocess, sys, threading, time
F = "/home/user/f20"; BIN = f"{F}/bin2"; E = f"{BIN}/e0"
OUT = sys.argv[1]; VARS = sys.argv[2:] or ["control", "swap", "trunc", "garbage", "rmrace"] + [f"swap{k}" for k in "FDEPLSRN"]
os.makedirs(OUT, exist_ok=True)
TRACE = f"{F}/corpus/trace-dev.tsv"; PRE = f"{OUT}/trace-e0-3.tsv"
with open(TRACE) as f, open(PRE, "w") as g:
    for i, l in enumerate(f):
        if i == 0 or int(l.split("\t")[1]) <= 3:
            g.write(l)
env0 = {k: v for k, v in os.environ.items() if not k.startswith("ZEROS3_")}

def crc32c(b, _t=[]):
    if not _t:
        for i in range(256):
            c = i
            for _ in range(8):
                c = (c >> 1) ^ 0x82F63B78 if c & 1 else c >> 1
            _t.append(c)
    c = 0xFFFFFFFF
    for x in b:
        c = _t[(c ^ x) & 0xFF] ^ (c >> 8)
    return c ^ 0xFFFFFFFF

def frame(kind, key, payload):
    b = b"ZPC1" + bytes([kind]) + key + struct.pack("<I", len(payload)) + payload
    return b + struct.pack("<I", crc32c(b))

def apply(S, e):
    env = dict(env0, F20_TRACE=TRACE, F20_CORPUS=f"{F}/corpus", F20_SPLIT="dev", F20_STORE=S, F20_EPOCH=str(e))
    subprocess.run([f"{BIN}/f20apply.test", "-test.run", "^TestF20Apply$", "-test.count=1"], env=env, check=True,
                   capture_output=True)

def optimize(S, extra=None):
    p = subprocess.run([E, "authority", "optimize", "-store", S, "-apply"], capture_output=True, text=True, env=env0)
    try:
        rep = json.loads(p.stdout)
    except Exception:
        rep = {}
    return p.returncode, rep, p.stderr[-1500:]

BASE = f"{F}/run/poison-base"
if not os.path.isdir(BASE):
    for e in range(3):
        apply(BASE, e)
        rc, _, err = optimize(BASE)
        assert rc == 0, err
    apply(BASE, 3)
rows = []
for v in VARS:
    S = f"{F}/run/poison-{v}"
    shutil.rmtree(S, ignore_errors=True)
    shutil.copytree(BASE, S, symlinks=True)
    pc = f"{S}/plan-cache"
    ents = sorted(n for n in os.listdir(pc) if len(n) == 64)
    raw = {n: open(f"{pc}/{n}", "rb").read() for n in ents}
    r = random.Random(20)
    touched = 0
    if v.startswith("swap"):
        only = v[4:]
        bykind = {}
        for n, b in raw.items():
            bykind.setdefault(chr(b[4]), []).append(n)
        for k, ns in bykind.items():
            if only and k != only or len(ns) < 2:
                continue
            perm = ns[1:] + ns[:1]  # rotate: every entry gets its neighbour's payload
            for a, b in zip(ns, perm):
                pa = raw[b][41:-4]
                open(f"{pc}/{a}", "wb").write(frame(raw[a][4], bytes.fromhex(a), pa))
                touched += 1
    elif v == "trunc":
        for n, b in raw.items():
            open(f"{pc}/{n}", "wb").write(b[: len(b) // 2])
            touched += 1
    elif v == "garbage":
        for i in range(50):
            key = bytes(r.randrange(256) for _ in range(32))
            open(f"{pc}/{key.hex()}", "wb").write(frame(ord("Z"), key, bytes(r.randrange(256) for _ in range(300))))
            open(f"{pc}/{key.hex()}.tmp{i}", "wb").write(b"partial")
            touched += 2
    stop = None
    if v == "rmrace":
        def rm():
            time.sleep(0.5)
            shutil.rmtree(pc, ignore_errors=True)
        stop = threading.Thread(target=rm); stop.start()
    t0 = time.time()
    rc, rep, err = optimize(S)
    wall = time.time() - t0
    if stop:
        stop.join()
    ch = rep.get("changes") or []
    import hashlib
    plan = hashlib.sha256(json.dumps(ch, sort_keys=True).encode()).hexdigest()[:16]
    ro = f"{OUT}/read-{v}.jsonl"
    if os.path.exists(ro):
        os.remove(ro)
    pr = subprocess.run([f"{BIN}/f19read.test", "-test.run", "^TestF19Read$", "-test.count=1"], capture_output=True,
                        text=True, env=dict(env0, F19_TRACE=PRE, F19_READ_STORE=S, F19_OUT=ro, F19_LABEL=v))
    agg = {"objects": 0, "mismatch": 0, "read_errors": 0, "state_errors": 0}
    if os.path.exists(ro):
        for l in open(ro):
            x = json.loads(l)
            for k in agg:
                agg[k] += x[k]
    vr = subprocess.run([E, "verify", "-store", S, "-deep", "-json"], capture_output=True, text=True, env=env0)
    ru = rep.get("reuse") or {}
    row = dict(variant=v, touched=touched, optimize_rc=rc, wall_s=round(wall, 2), plan_sha=plan, changes=len(ch),
               planned=(rep.get("planned") or {}).get("bytes"), applied=rep.get("applied"), failed=rep.get("failed"),
               corrupt=ru.get("corrupt", 0), hits=sum(x for k, x in ru.items() if k.endswith("_hits")),
               misses=sum(x for k, x in ru.items() if k.endswith("_misses")), read_rc=pr.returncode, verify_rc=vr.returncode,
               err=err[-300:] if rc else "", **agg)
    rows.append(row)
    print(json.dumps(row), flush=True)
    with open(f"{OUT}/poison.jsonl", "a") as f:
        f.write(json.dumps(row) + "\n")
