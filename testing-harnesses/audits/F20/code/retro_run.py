#!/usr/bin/env python3
"""F20 X1 retrospective: every DF close release (bin-retro/dfNN, built by retro_build.sh) plans the same snapshot
store from a cold plan cache with ZEROS3_F20_FIXEXE=1 (no -apply). The plan-cache directories are then compared
release to release: an entry present in both (same key = same cache version, policy JSON, kind and inputs) either
has byte-identical analysis (the upgrade could have reused it) or not (the upgrade changed the analysis for these
inputs, so invalidation was necessary). Output: retro.tsv (pairs x kind) and retro-runs.tsv (per release).
usage: python3 -I retro_run.py SNAPSHOT_STORE OUT_DIR [release ...]"""
import collections, hashlib, json, os, resource, shutil, subprocess, sys, time, zlib
SNAP, OUT = sys.argv[1:3]
RELS = sys.argv[3:] or [f"df{n}" for n in range(24, 40)]
BIN = "/home/user/f20/bin-retro"
RUN = "/home/user/f20/run/retro"
os.makedirs(OUT, exist_ok=True)
env = {k: v for k, v in os.environ.items() if not k.startswith("ZEROS3_")}
env["ZEROS3_F20_FIXEXE"] = "1"

def entries(d):
    out = {}
    for n in os.listdir(d):
        if len(n) != 64:
            continue
        b = open(os.path.join(d, n), "rb").read()
        if len(b) < 45:
            continue
        kind = chr(b[4])
        payload = zlib.decompress(b[41:-4], -15)
        out[n] = (kind, hashlib.sha256(payload).hexdigest(), len(payload))
    return out

runs = open(os.path.join(OUT, "retro-runs.tsv"), "w")
runs.write("release\trc\tcpu_s\twall_s\tentries\tcache_bytes\tplan_sha\tchanges\tplanned_bytes\n")
prev = None
pairs = open(os.path.join(OUT, "retro.tsv"), "w")
pairs.write("from\tto\tkind\tsame_key_same_analysis\tsame_key_diff_analysis\tonly_from\tonly_to\n")
for rel in RELS:
    S = os.path.join(RUN, rel)
    shutil.rmtree(S, ignore_errors=True)
    shutil.copytree(SNAP, S, symlinks=True)
    shutil.rmtree(os.path.join(S, "plan-cache"), ignore_errors=True)
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t0 = time.perf_counter()
    p = subprocess.run([os.path.join(BIN, rel), "authority", "optimize", "-store", S], capture_output=True, text=True, env=env)
    wall = time.perf_counter() - t0; r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    cpu = r1.ru_utime - r0.ru_utime + r1.ru_stime - r0.ru_stime
    plan, nch, pb = "", "", ""
    try:
        rep = json.loads(p.stdout)
        ch = rep.get("changes") or []
        plan = hashlib.sha256(json.dumps(ch, sort_keys=True).encode()).hexdigest()[:16]
        nch = len(ch); pb = (rep.get("planned") or {}).get("bytes")
    except Exception:
        open(os.path.join(OUT, f"err-{rel}.txt"), "w").write(p.stdout[-3000:] + "\n---\n" + p.stderr[-3000:])
    pc = os.path.join(S, "plan-cache")
    ent = entries(pc) if os.path.isdir(pc) else {}
    cb = sum(os.lstat(os.path.join(pc, n)).st_size for n in os.listdir(pc)) if os.path.isdir(pc) else 0
    runs.write(f"{rel}\t{p.returncode}\t{cpu:.2f}\t{wall:.2f}\t{len(ent)}\t{cb}\t{plan}\t{nch}\t{pb}\n"); runs.flush()
    json.dump(ent, open(os.path.join(OUT, f"entries-{rel}.json"), "w"))
    if prev:
        pr, pe = prev
        c = collections.defaultdict(lambda: [0, 0, 0, 0])
        for k, (kind, h, n) in pe.items():
            if k in ent:
                c[kind][0 if ent[k][1] == h else 1] += 1
            else:
                c[kind][2] += 1
        for k, (kind, h, n) in ent.items():
            if k not in pe:
                c[kind][3] += 1
        for kind in sorted(c):
            pairs.write(f"{pr}\t{rel}\t{kind}\t" + "\t".join(map(str, c[kind])) + "\n")
        pairs.flush()
    prev = (rel, ent)
    shutil.rmtree(S, ignore_errors=True)
print(open(os.path.join(OUT, "retro-runs.tsv")).read())
